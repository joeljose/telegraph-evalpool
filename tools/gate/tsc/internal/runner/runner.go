// Package runner loads Telegraph Protocol scoring modules and calls them
// through the protocol's WASM ABI.
//
// A scoring module is a standalone `wasm32-unknown-unknown` binary with zero
// imports (no WASI) that exports:
//
//	alloc(size: i32) -> i32
//	dealloc(ptr: i32, size: i32)
//	rank_answer(q_ptr, q_len, gt_ptr, gt_len, ma_ptr, ma_len: i32) -> f32
//
// The calling convention is the classic ptr+len string bridge: for each of
// question / ground_truth / miner_answer the host calls the module's own
// alloc, writes the UTF-8 bytes into the module's exported memory at the
// returned offset, then calls rank_answer with the six integers. The result
// is a single f32 that the protocol requires to lie in [0, 1].
//
// Every module in the corpus is untrusted. wazero sandboxes it, but this
// package additionally applies a per-call context deadline, a linear-memory
// page cap, and panic recovery so that a module which traps, hangs, allocates
// wildly or returns NaN is recorded as a failure rather than taking the
// process down with it.
package runner

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

// Protocol ABI constants.
const (
	// FuncAlloc is the module's own allocator, used by the host to obtain a
	// writable offset inside the module's linear memory.
	FuncAlloc = "alloc"
	// FuncDealloc releases a previous allocation. Most modules make it a no-op.
	FuncDealloc = "dealloc"
	// FuncRankAnswer is the only export the validator calls per miner per epoch.
	FuncRankAnswer = "rank_answer"
	// MemoryExport is the linear memory the host writes input strings into.
	MemoryExport = "memory"

	// MaxModuleBytes is the protocol's hard cap on a scoring module binary.
	MaxModuleBytes = 32 << 20

	// MaxMinerAnswerBytes is the host runtime's cap on a single miner answer.
	// Exceeding it is a *host* rejection, not a module fault: the node never
	// calls rank_answer at all, and the candidate registration fails with
	//
	//	wasm/runtime: miner_answer too large (550184 > 131072 bytes)
	//
	// A fixture or replay row above this size can therefore sink a module that
	// is otherwise perfectly well behaved.
	MaxMinerAnswerBytes = 131072
)

// AnswerTooLargeError reports a miner answer the host runtime refuses to pass
// into a module. It is deliberately distinct from every module-side failure.
type AnswerTooLargeError struct {
	Size  int
	Limit int
}

func (e *AnswerTooLargeError) Error() string {
	return fmt.Sprintf("wasm/runtime: miner_answer too large (%d > %d bytes)", e.Size, e.Limit)
}

// IsHostRejection reports whether err is the host refusing the input rather
// than the module misbehaving.
func IsHostRejection(err error) bool {
	var tooLarge *AnswerTooLargeError
	return errors.As(err, &tooLarge)
}

// TimeoutError reports a call that outran its deadline.
//
// It is a distinct type because a timeout is not a measurement. A module that
// did not finish has no score, and treating one as zero would quietly turn
// "we could not measure this" into "this scored nothing" - which, in an
// exploitability report, reads as "this module is safe".
type TimeoutError struct {
	Limit time.Duration
	Err   error
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("timed out after %s: %v", e.Limit, e.Err)
}

func (e *TimeoutError) Unwrap() error { return e.Err }

// IsTimeout reports whether err is a deadline overrun.
func IsTimeout(err error) bool {
	var t *TimeoutError
	return errors.As(err, &t)
}

// IsUnmeasured reports whether err means the module produced no usable score
// through no fault of its scoring logic - a deadline overrun or a host-side
// refusal of the input.
func IsUnmeasured(err error) bool { return IsTimeout(err) || IsHostRejection(err) }

// Canonical signatures of the three required exports, in the textual form
// produced by signatureOf.
const (
	SigAlloc      = "(i32) -> (i32)"
	SigDealloc    = "(i32, i32) -> ()"
	SigRankAnswer = "(i32, i32, i32, i32, i32, i32) -> (f32)"
)

// Defaults for Config. They are deliberately generous enough for the largest
// module observed in the live corpus (1425 pages of linear memory, ~31 MB of
// binary) while still bounding a hostile one.
const (
	// DefaultTimeout bounds one scoring call. It is set from measurement, not
	// taste: several corpus modules with multi-megabyte embedded blobs take
	// tens of seconds on a *short* answer, because a short answer gives them
	// nothing to match and they fall back to scanning the whole blob. Module
	// 295 takes ~60 s on a two-character answer and 6 ms on a long one. A
	// timeout is always reported as "not measured", never as a score of zero,
	// so raising this trades wall clock for coverage rather than correctness.
	DefaultTimeout          = 30 * time.Second
	DefaultMemoryLimitPages = uint32(2048) // 2048 * 64 KiB == 128 MiB
)

// Config tunes the sandbox a module is executed in. The zero value is valid
// and selects the defaults above.
type Config struct {
	// Timeout bounds a single Score call, covering instantiation, the alloc
	// calls and rank_answer itself.
	Timeout time.Duration
	// MemoryLimitPages caps linear memory in 64 KiB WASM pages.
	MemoryLimitPages uint32
	// ReuseInstance keeps one instance alive across Score calls instead of
	// instantiating a fresh one each time. It is markedly faster for modules
	// with multi-megabyte data segments, but the protocol promises modules
	// "fresh memory" on every call, so a module with a bump allocator may
	// behave differently under reuse. Off by default: fidelity over speed.
	ReuseInstance bool
	// Interpreter selects wazero's interpreter backend instead of the
	// optimising compiler. Slower, but available on every platform.
	Interpreter bool
}

func (c Config) withDefaults() Config {
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.MemoryLimitPages == 0 {
		c.MemoryLimitPages = DefaultMemoryLimitPages
	}
	return c
}

// Violation names a way in which a module's return value breaks the protocol's
// contract that rank_answer yields an f32 in [0, 1]. Violations are reported,
// never silently coerced.
type Violation string

// Violation values.
const (
	ViolationNone     Violation = ""
	ViolationNaN      Violation = "nan"
	ViolationInfinite Violation = "infinite"
	ViolationRange    Violation = "out_of_range"
)

// ScoreResult is the outcome of one successful rank_answer call. A result may
// be returned together with a non-empty Violation, in which case Raw holds the
// offending value exactly as the module produced it.
type ScoreResult struct {
	// Raw is the f32 the module returned, unmodified.
	Raw float32 `json:"raw"`
	// Violation is non-empty when Raw is not a valid protocol score.
	Violation Violation `json:"violation,omitempty"`
	// Elapsed is the wall-clock cost of the call, including instantiation.
	Elapsed time.Duration `json:"elapsed_ns"`
}

// Value returns the raw score widened to float64. It is NaN when the module
// returned NaN; callers that need a usable number should use Clamped.
func (r ScoreResult) Value() float64 { return float64(r.Raw) }

// Clamped returns the score projected into [0, 1], with NaN mapped to 0. Use
// it for aggregate statistics; use Value plus Violation to report the truth.
func (r ScoreResult) Clamped() float64 {
	v := float64(r.Raw)
	switch {
	case math.IsNaN(v):
		return 0
	case v < 0:
		return 0
	case v > 1:
		return 1
	}
	return v
}

// Valid reports whether the module returned a well-formed protocol score.
func (r ScoreResult) Valid() bool { return r.Violation == ViolationNone }

// Export describes one exported item of a compiled module.
type Export struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
	// Signature is set for functions only, e.g. "(i32) -> (i32)".
	Signature string `json:"signature,omitempty"`
}

// Import describes one import a module declares. The protocol forbids all of
// them, so a non-empty slice is by itself a structural rejection.
type Import struct {
	Module string `json:"module"`
	Name   string `json:"name"`
}

// String renders the import in "module.name" form.
func (i Import) String() string { return i.Module + "." + i.Name }

// Module is a compiled, ready-to-call scoring module. It is not safe for
// concurrent use: give each worker goroutine its own Module.
type Module struct {
	name string
	path string
	size int

	cfg  Config
	rt   wazero.Runtime
	code wazero.CompiledModule

	// inst is non-nil only when Config.ReuseInstance is set.
	inst api.Module

	exports []Export
	imports []Import
	byName  map[string]Export
}

// Open compiles the scoring module at path.
func Open(ctx context.Context, path string, cfg Config) (*Module, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read module: %w", err)
	}
	m, err := OpenBytes(ctx, filepath.Base(path), src, cfg)
	if err != nil {
		return nil, err
	}
	m.path = path
	return m, nil
}

// OpenBytes compiles a scoring module already held in memory. name is used
// only for diagnostics.
func OpenBytes(ctx context.Context, name string, src []byte, cfg Config) (*Module, error) {
	cfg = cfg.withDefaults()
	if len(src) == 0 {
		return nil, errors.New("empty module")
	}

	rtCfg := wazero.NewRuntimeConfig()
	if cfg.Interpreter {
		rtCfg = wazero.NewRuntimeConfigInterpreter()
	}
	rtCfg = rtCfg.
		WithMemoryLimitPages(cfg.MemoryLimitPages).
		// Without this a module stuck in a loop ignores the deadline entirely.
		WithCloseOnContextDone(true)

	rt := wazero.NewRuntimeWithConfig(ctx, rtCfg)

	code, err := compileGuarded(ctx, rt, src)
	if err != nil {
		_ = rt.Close(ctx)
		return nil, err
	}

	m := &Module{
		name:   name,
		size:   len(src),
		cfg:    cfg,
		rt:     rt,
		code:   code,
		byName: map[string]Export{},
	}
	m.collectDefinitions()
	return m, nil
}

// compileGuarded compiles src, converting a panic from inside the compiler
// (a malformed section can provoke one) into an ordinary error.
func compileGuarded(ctx context.Context, rt wazero.Runtime, src []byte) (code wazero.CompiledModule, err error) {
	defer func() {
		if r := recover(); r != nil {
			code, err = nil, fmt.Errorf("compile panicked: %v", r)
		}
	}()
	code, err = rt.CompileModule(ctx, src)
	if err != nil {
		return nil, fmt.Errorf("compile module: %w", err)
	}
	return code, nil
}

func (m *Module) collectDefinitions() {
	for _, def := range m.code.ImportedFunctions() {
		mod, nm, _ := def.Import()
		m.imports = append(m.imports, Import{Module: mod, Name: nm})
	}
	for _, def := range m.code.ImportedMemories() {
		mod, nm, _ := def.Import()
		m.imports = append(m.imports, Import{Module: mod, Name: nm})
	}
	for name, def := range m.code.ExportedFunctions() {
		e := Export{Name: name, Kind: "func", Signature: signatureOf(def)}
		m.exports = append(m.exports, e)
		m.byName[name] = e
	}
	for name := range m.code.ExportedMemories() {
		e := Export{Name: name, Kind: "memory"}
		m.exports = append(m.exports, e)
		m.byName[name] = e
	}
}

// signatureOf renders a function definition as "(i32, i32) -> (f32)".
func signatureOf(def api.FunctionDefinition) string {
	var b strings.Builder
	b.WriteByte('(')
	for i, t := range def.ParamTypes() {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(api.ValueTypeName(t))
	}
	b.WriteString(") -> (")
	for i, t := range def.ResultTypes() {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(api.ValueTypeName(t))
	}
	b.WriteByte(')')
	return b.String()
}

// Name returns the module's diagnostic name (usually its file name).
func (m *Module) Name() string { return m.name }

// Path returns the file the module was loaded from, empty for OpenBytes.
func (m *Module) Path() string { return m.path }

// Size returns the module's size in bytes.
func (m *Module) Size() int { return m.size }

// Exports returns every exported function and memory, in unspecified order.
func (m *Module) Exports() []Export {
	out := make([]Export, len(m.exports))
	copy(out, m.exports)
	return out
}

// Imports returns every import the module declares. The protocol requires
// this to be empty.
func (m *Module) Imports() []Import {
	out := make([]Import, len(m.imports))
	copy(out, m.imports)
	return out
}

// Export looks up a single export by name.
func (m *Module) Export(name string) (Export, bool) {
	e, ok := m.byName[name]
	return e, ok
}

// Close releases the runtime and every instance derived from it.
func (m *Module) Close(ctx context.Context) error {
	if m == nil || m.rt == nil {
		return nil
	}
	err := m.rt.Close(ctx)
	m.rt, m.code, m.inst = nil, nil, nil
	return err
}

// Score writes the three strings into the module and calls rank_answer.
//
// The call runs under its own deadline derived from Config.Timeout. A trap,
// a deadline overrun, a hostile allocator or a panic inside wazero all come
// back as an error; a syntactically successful call that returned NaN or a
// value outside [0, 1] comes back as a ScoreResult with a Violation set.
func (m *Module) Score(ctx context.Context, question, groundTruth, minerAnswer string) (ScoreResult, error) {
	if m.rt == nil {
		return ScoreResult{}, errors.New("module is closed")
	}
	if n := len(minerAnswer); n > MaxMinerAnswerBytes {
		return ScoreResult{}, &AnswerTooLargeError{Size: n, Limit: MaxMinerAnswerBytes}
	}
	callCtx, cancel := context.WithTimeout(ctx, m.cfg.Timeout)
	defer cancel()

	start := time.Now()
	raw, err := m.callRankAnswer(callCtx, question, groundTruth, minerAnswer)
	elapsed := time.Since(start)

	if err != nil {
		if callCtx.Err() != nil && ctx.Err() == nil {
			return ScoreResult{Elapsed: elapsed}, &TimeoutError{Limit: m.cfg.Timeout, Err: err}
		}
		return ScoreResult{Elapsed: elapsed}, err
	}
	return ScoreResult{Raw: raw, Violation: classify(raw), Elapsed: elapsed}, nil
}

// classify decides whether a returned f32 honours the protocol's contract.
func classify(v float32) Violation {
	f := float64(v)
	switch {
	case math.IsNaN(f):
		return ViolationNaN
	case math.IsInf(f, 0):
		return ViolationInfinite
	case f < 0 || f > 1:
		return ViolationRange
	}
	return ViolationNone
}

// callRankAnswer performs the whole ABI dance under panic protection.
func (m *Module) callRankAnswer(ctx context.Context, question, groundTruth, minerAnswer string) (score float32, err error) {
	defer func() {
		if r := recover(); r != nil {
			score, err = 0, fmt.Errorf("module panicked the host: %v", r)
		}
	}()

	inst, release, err := m.instance(ctx)
	if err != nil {
		return 0, err
	}
	defer release()

	rank := inst.ExportedFunction(FuncRankAnswer)
	if rank == nil {
		return 0, fmt.Errorf("missing export %q", FuncRankAnswer)
	}
	mem := inst.Memory()
	if mem == nil {
		return 0, fmt.Errorf("missing export %q", MemoryExport)
	}
	alloc := inst.ExportedFunction(FuncAlloc)
	if alloc == nil {
		return 0, fmt.Errorf("missing export %q", FuncAlloc)
	}

	args := make([]uint64, 0, 6)
	for _, s := range [3]string{question, groundTruth, minerAnswer} {
		ptr, err := writeString(ctx, alloc, mem, s)
		if err != nil {
			return 0, err
		}
		args = append(args, api.EncodeI32(ptr), api.EncodeI32(int32(len(s))))
	}

	res, err := rank.Call(ctx, args...)
	if err != nil {
		return 0, fmt.Errorf("%s trapped: %w", FuncRankAnswer, err)
	}
	if len(res) != 1 {
		return 0, fmt.Errorf("%s returned %d values, want 1", FuncRankAnswer, len(res))
	}
	return api.DecodeF32(res[0]), nil
}

// writeString allocates len(s) bytes inside the module and copies s there,
// returning the module-relative pointer.
func writeString(ctx context.Context, alloc api.Function, mem api.Memory, s string) (int32, error) {
	n := len(s)
	if n > math.MaxInt32 {
		return 0, fmt.Errorf("input of %d bytes exceeds the i32 ABI", n)
	}
	res, err := alloc.Call(ctx, api.EncodeI32(int32(n)))
	if err != nil {
		return 0, fmt.Errorf("%s(%d) trapped: %w", FuncAlloc, n, err)
	}
	if len(res) != 1 {
		return 0, fmt.Errorf("%s returned %d values, want 1", FuncAlloc, len(res))
	}
	ptr := api.DecodeI32(res[0])
	if n == 0 {
		// Nothing to copy. A module is free to return any pointer, including
		// 0, for a zero-length request; writing 0 bytes to it is a no-op.
		return ptr, nil
	}
	if ptr < 0 {
		return 0, fmt.Errorf("%s(%d) returned negative pointer %d", FuncAlloc, n, ptr)
	}
	if !mem.Write(uint32(ptr), []byte(s)) {
		return 0, fmt.Errorf("%s(%d) returned pointer %d outside the %d-byte memory",
			FuncAlloc, n, ptr, mem.Size())
	}
	return ptr, nil
}

// instance returns an instance to call, plus a release func. With
// ReuseInstance the release is a no-op and the instance lives until Close.
func (m *Module) instance(ctx context.Context) (api.Module, func(), error) {
	if m.cfg.ReuseInstance && m.inst != nil {
		return m.inst, func() {}, nil
	}
	// An empty name lets the same compiled module be instantiated repeatedly.
	// Start functions are suppressed: scoring modules are reactor-style
	// cdylibs with no _start, and running an arbitrary one would be a gift to
	// a hostile binary.
	cfg := wazero.NewModuleConfig().WithName("").WithStartFunctions()
	inst, err := m.rt.InstantiateModule(ctx, m.code, cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("instantiate: %w", err)
	}
	if m.cfg.ReuseInstance {
		m.inst = inst
		return inst, func() {}, nil
	}
	return inst, func() { _ = inst.Close(context.WithoutCancel(ctx)) }, nil
}

// LoadFailure names a class of module-load failure, using the vocabulary the
// live node's own rejection messages use. Naming them matters because the
// remedy differs completely: a bad magic number is a wrong file, a malformed
// custom section is a broken post-processing step, and unresolved imports are
// almost always a wasm-bindgen build shipped instead of a bare
// wasm32-unknown-unknown one.
type LoadFailure string

// LoadFailure values.
const (
	LoadFailureNone           LoadFailure = ""
	LoadFailureNotWasm        LoadFailure = "invalid magic number"
	LoadFailureMalformed      LoadFailure = "malformed section"
	LoadFailureUnresolvedImps LoadFailure = "unresolved imports"
	LoadFailureUnsupported    LoadFailure = "unsupported feature"
	LoadFailureOther          LoadFailure = "load failed"
)

// Remedy is a one-line explanation of what produced this failure class.
func (f LoadFailure) Remedy() string {
	switch f {
	case LoadFailureNotWasm:
		return "the file is not a WASM binary - check that the upload is the " +
			"target/wasm32-unknown-unknown/release artifact and not a wrapper or an HTML error page"
	case LoadFailureMalformed:
		return "a section is corrupt - usually a post-processing step (wasm-opt, a stripper, " +
			"a CDN rewriting the body) damaged the binary"
	case LoadFailureUnresolvedImps:
		return "the module imports host functions - a wasm-bindgen or WASI build was uploaded " +
			"instead of a bare wasm32-unknown-unknown one; the protocol allows zero imports"
	case LoadFailureUnsupported:
		return "the binary uses a WASM feature the node's runtime does not enable"
	case LoadFailureOther:
		return "the runtime refused the module"
	}
	return ""
}

// ClassifyLoadError maps a compile or instantiate error onto a LoadFailure.
func ClassifyLoadError(err error) LoadFailure {
	if err == nil {
		return LoadFailureNone
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "magic"):
		return LoadFailureNotWasm
	case strings.Contains(msg, "not instantiated"), strings.Contains(msg, "import"):
		return LoadFailureUnresolvedImps
	case strings.Contains(msg, "malformed"), strings.Contains(msg, "invalid section"),
		strings.Contains(msg, "section"), strings.Contains(msg, "unexpected end"):
		return LoadFailureMalformed
	case strings.Contains(msg, "feature"), strings.Contains(msg, "not supported"),
		strings.Contains(msg, "unsupported"):
		return LoadFailureUnsupported
	}
	return LoadFailureOther
}

// ScoreIsolated scores on a guaranteed-fresh instance, ignoring
// Config.ReuseInstance.
//
// Score already instantiates per call by default, so this is not the normal
// path. It exists so that a caller about to report a *finding* - a module
// accused of breaking a gate - can re-take the measurement on a module that
// provably shares nothing with any earlier call. An accusation should never
// rest on a single call that some other call could, in principle, have
// influenced.
func (m *Module) ScoreIsolated(ctx context.Context, question, groundTruth, minerAnswer string) (ScoreResult, error) {
	if !m.cfg.ReuseInstance {
		return m.Score(ctx, question, groundTruth, minerAnswer)
	}
	isolated := *m
	isolated.cfg.ReuseInstance = false
	isolated.inst = nil
	return isolated.Score(ctx, question, groundTruth, minerAnswer)
}
