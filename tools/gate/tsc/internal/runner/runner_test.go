package runner_test

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/touchstone/tsc/internal/runner"
	"github.com/touchstone/tsc/internal/testmod"
)

func open(t *testing.T, cfg runner.Config) *runner.Module {
	t.Helper()
	mod, err := runner.OpenBytes(context.Background(), "mini.wasm", testmod.Bytes(), cfg)
	if err != nil {
		t.Fatalf("OpenBytes: %v", err)
	}
	t.Cleanup(func() { _ = mod.Close(context.Background()) })
	return mod
}

func TestOpenBytesRejectsEmpty(t *testing.T) {
	if _, err := runner.OpenBytes(context.Background(), "empty", nil, runner.Config{}); err == nil {
		t.Fatal("expected an error for an empty module")
	}
}

func TestOpenBytesRejectsGarbage(t *testing.T) {
	_, err := runner.OpenBytes(context.Background(), "garbage",
		[]byte{0x00, 0x61, 0x73, 0x6d, 0xff, 0xff, 0xff, 0xff}, runner.Config{})
	if err == nil {
		t.Fatal("expected an error for a malformed module")
	}
}

func TestExportsAndImports(t *testing.T) {
	mod := open(t, runner.Config{})

	if got := mod.Imports(); len(got) != 0 {
		t.Fatalf("imports = %v, want none", got)
	}
	want := map[string]string{
		runner.FuncAlloc:      runner.SigAlloc,
		runner.FuncDealloc:    runner.SigDealloc,
		runner.FuncRankAnswer: runner.SigRankAnswer,
	}
	for name, sig := range want {
		exp, ok := mod.Export(name)
		if !ok {
			t.Fatalf("missing export %q", name)
		}
		if exp.Signature != sig {
			t.Fatalf("%s signature = %q, want %q", name, exp.Signature, sig)
		}
		if exp.Kind != "func" {
			t.Fatalf("%s kind = %q, want func", name, exp.Kind)
		}
	}
	mem, ok := mod.Export(runner.MemoryExport)
	if !ok || mem.Kind != "memory" {
		t.Fatalf("memory export = %+v, %v", mem, ok)
	}
	if mod.Size() != len(testmod.Bytes()) {
		t.Fatalf("Size = %d, want %d", mod.Size(), len(testmod.Bytes()))
	}
}

// TestBridgeWritesStringsInOrder pins the calling convention: the fixture
// module scores a common-prefix ratio of ground_truth against miner_answer, so
// a wrong argument order or a short write would move the score.
func TestBridgeWritesStringsInOrder(t *testing.T) {
	mod := open(t, runner.Config{})
	ctx := context.Background()

	cases := []struct {
		name        string
		q, gt, ma   string
		want        float64
		wantViolate runner.Violation
	}{
		{name: "verbatim self-match", q: "q", gt: "hello world", ma: "hello world", want: 1},
		{name: "half-length prefix", q: "q", gt: "abcdefgh", ma: "abcd", want: 0.5},
		{name: "no shared prefix", q: "q", gt: "abcdefgh", ma: "zzzzzzzz", want: 0},
		{name: "blank answer scores exactly zero", q: "q", gt: "abcd", ma: "", want: 0},
		{name: "answer longer than ground truth", q: "q", gt: "abcd", ma: "abcdefgh", want: 0.5},
		{name: "multibyte payload survives the round trip", q: "q", gt: "東京都", ma: "東京都", want: 1},
		{name: "NUL bytes are copied verbatim", q: "q", gt: "a\x00b", ma: "a\x00b", want: 1},
		{name: "invalid UTF-8 is copied verbatim", q: "q", gt: "\xff\xfe", ma: "\xff\xfe", want: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := mod.Score(ctx, tc.q, tc.gt, tc.ma)
			if err != nil {
				t.Fatalf("Score: %v", err)
			}
			if math.Abs(res.Value()-tc.want) > 1e-6 {
				t.Fatalf("score = %v, want %v", res.Value(), tc.want)
			}
			if res.Violation != tc.wantViolate {
				t.Fatalf("violation = %q, want %q", res.Violation, tc.wantViolate)
			}
		})
	}
}

func TestQuestionIsPassedThrough(t *testing.T) {
	// The fixture switches behaviour on the question's first byte, so this
	// only passes if the question really reaches the module.
	mod := open(t, runner.Config{})
	res, err := mod.Score(context.Background(), testmod.ModeOutOfRange+"ad", "gt", "gt")
	if err != nil {
		t.Fatalf("Score: %v", err)
	}
	if res.Raw != 2.5 {
		t.Fatalf("score = %v, want 2.5", res.Raw)
	}
}

func TestViolationsAreReportedNotCoerced(t *testing.T) {
	mod := open(t, runner.Config{})
	ctx := context.Background()

	t.Run("NaN", func(t *testing.T) {
		res, err := mod.Score(ctx, testmod.ModeNaN+"an", "gt", "answer")
		if err != nil {
			t.Fatalf("Score: %v", err)
		}
		if res.Violation != runner.ViolationNaN {
			t.Fatalf("violation = %q, want %q", res.Violation, runner.ViolationNaN)
		}
		if !math.IsNaN(res.Value()) {
			t.Fatalf("Value = %v, want NaN preserved", res.Value())
		}
		if res.Clamped() != 0 {
			t.Fatalf("Clamped = %v, want 0", res.Clamped())
		}
		if res.Valid() {
			t.Fatal("Valid = true, want false")
		}
	})

	t.Run("out of range", func(t *testing.T) {
		res, err := mod.Score(ctx, testmod.ModeOutOfRange+"ig", "gt", "answer")
		if err != nil {
			t.Fatalf("Score: %v", err)
		}
		if res.Violation != runner.ViolationRange {
			t.Fatalf("violation = %q, want %q", res.Violation, runner.ViolationRange)
		}
		if res.Raw != 2.5 {
			t.Fatalf("Raw = %v, want the module's own 2.5", res.Raw)
		}
		if res.Clamped() != 1 {
			t.Fatalf("Clamped = %v, want 1", res.Clamped())
		}
	})
}

func TestTrapBecomesAnError(t *testing.T) {
	mod := open(t, runner.Config{})
	_, err := mod.Score(context.Background(), testmod.ModeTrap+"plode", "gt", "answer")
	if err == nil {
		t.Fatal("expected an error from a trapping module")
	}
	if !strings.Contains(err.Error(), "rank_answer") {
		t.Fatalf("error %q does not name the failing export", err)
	}
}

func TestHangHitsTheDeadline(t *testing.T) {
	mod := open(t, runner.Config{Timeout: 150 * time.Millisecond})
	start := time.Now()
	_, err := mod.Score(context.Background(), testmod.ModeHang+"oop", "gt", "answer")
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected a timeout error from a spinning module")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("error = %q, want a timeout", err)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("deadline was not enforced: took %s", elapsed)
	}
}

// TestHangDoesNotPoisonLaterCalls checks that a module closed by its own
// deadline is not reused for the next call.
func TestHangDoesNotPoisonLaterCalls(t *testing.T) {
	mod := open(t, runner.Config{Timeout: 150 * time.Millisecond})
	if _, err := mod.Score(context.Background(), testmod.ModeHang, "gt", "answer"); err == nil {
		t.Fatal("expected a timeout")
	}
	res, err := mod.Score(context.Background(), "q", "hello", "hello")
	if err != nil {
		t.Fatalf("call after a timeout failed: %v", err)
	}
	if res.Raw != 1 {
		t.Fatalf("score after a timeout = %v, want 1", res.Raw)
	}
}

func TestLargeAnswerIsAccepted(t *testing.T) {
	mod := open(t, runner.Config{})
	big := strings.Repeat("x", 64<<10)
	res, err := mod.Score(context.Background(), "q", big, big)
	if err != nil {
		t.Fatalf("Score with a 64 KB answer: %v", err)
	}
	if res.Raw != 1 {
		t.Fatalf("score = %v, want 1", res.Raw)
	}
}

// TestOversizedAnswerIsReportedNotPanicked drives the allocator past the
// memory the fixture owns; the host must report it, not crash.
func TestOversizedAnswerIsReportedNotPanicked(t *testing.T) {
	mod := open(t, runner.Config{})
	_, err := mod.Score(context.Background(), "q", "gt", strings.Repeat("y", 4<<20))
	if err == nil {
		t.Fatal("expected an error when the module cannot hold the input")
	}
}

func TestReuseInstanceStillScores(t *testing.T) {
	mod := open(t, runner.Config{ReuseInstance: true})
	for i := 0; i < 3; i++ {
		res, err := mod.Score(context.Background(), "q", "hello", "hello")
		if err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
		if res.Raw != 1 {
			t.Fatalf("call %d score = %v, want 1", i, res.Raw)
		}
	}
}

func TestInterpreterBackendMatchesCompiler(t *testing.T) {
	compiled := open(t, runner.Config{})
	interpreted := open(t, runner.Config{Interpreter: true})
	a, err := compiled.Score(context.Background(), "q", "abcdefgh", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	b, err := interpreted.Score(context.Background(), "q", "abcdefgh", "abcd")
	if err != nil {
		t.Fatal(err)
	}
	if a.Raw != b.Raw {
		t.Fatalf("compiler %v != interpreter %v", a.Raw, b.Raw)
	}
}

func TestScoreAfterCloseIsAnError(t *testing.T) {
	mod, err := runner.OpenBytes(context.Background(), "mini.wasm", testmod.Bytes(), runner.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := mod.Close(context.Background()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := mod.Score(context.Background(), "q", "gt", "ma"); err == nil {
		t.Fatal("expected an error after Close")
	}
}

func TestScoreResultHelpers(t *testing.T) {
	cases := []struct {
		raw     float32
		clamped float64
		valid   bool
	}{
		{0, 0, true},
		{0.5, 0.5, true},
		{1, 1, true},
		{-0.25, 0, false},
		{4, 1, false},
		{float32(math.NaN()), 0, false},
	}
	for _, tc := range cases {
		res := runner.ScoreResult{Raw: tc.raw}
		if math.IsNaN(float64(tc.raw)) {
			res.Violation = runner.ViolationNaN
		} else if tc.raw < 0 || tc.raw > 1 {
			res.Violation = runner.ViolationRange
		}
		if res.Clamped() != tc.clamped {
			t.Fatalf("Clamped(%v) = %v, want %v", tc.raw, res.Clamped(), tc.clamped)
		}
		if res.Valid() != tc.valid {
			t.Fatalf("Valid(%v) = %v, want %v", tc.raw, res.Valid(), tc.valid)
		}
	}
}
