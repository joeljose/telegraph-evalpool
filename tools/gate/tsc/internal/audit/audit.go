// Package audit sweeps a whole corpus of scoring modules through the
// adversarial gauntlet.
//
// The corpus is untrusted and large, so the sweep is built around three
// properties: a bounded worker pool, a per-module deadline, and crash
// isolation, meaning one binary that traps, hangs, exhausts memory or panics
// inside the runtime is recorded as a failed row and never takes the run down.
package audit

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/touchstone/tsc/internal/attacks"
	"github.com/touchstone/tsc/internal/corpus"
	"github.com/touchstone/tsc/internal/fixtures"
	"github.com/touchstone/tsc/internal/gauntlet"
	"github.com/touchstone/tsc/internal/runner"
)

// DefaultModuleTimeout bounds a single module's whole gauntlet, compilation
// included.
const DefaultModuleTimeout = 5 * time.Minute

// defaultWorkers is the pool size used when Options.Workers is unset.
func defaultWorkers() int { return runtime.NumCPU() }

// Options tunes a corpus sweep.
type Options struct {
	// CorpusDir holds the .wasm files.
	CorpusDir string
	// ManifestPath is the corpus manifest supplying intent, author and
	// champion metadata. Empty means "look next to the corpus directory".
	ManifestPath string
	// FixturesDir is where per-intent fixture files live.
	FixturesDir string
	// ChampionsOnly restricts the sweep to the current per-intent champions.
	ChampionsOnly bool
	// Workers is the pool size. Zero means runtime.NumCPU().
	Workers int
	// ModuleTimeout bounds one module's whole gauntlet.
	ModuleTimeout time.Duration
	// Runner configures the sandbox each module runs in.
	Runner runner.Config
	// Gauntlet configures the attack run.
	Gauntlet gauntlet.Options
	// Limit caps how many modules are swept. Zero means all.
	Limit int
	// Progress, when non-nil, is called as each module finishes. It must be
	// safe for concurrent use.
	Progress func(done, total int, res ModuleResult)
}

// ModuleResult is one module's row in the audit.
type ModuleResult struct {
	File           string `json:"file"`
	RegistrationID int    `json:"registration_id,omitempty"`
	Intent         string `json:"intent,omitempty"`
	Author         string `json:"author,omitempty"`
	IsChampion     bool   `json:"is_champion"`
	Size           int    `json:"size"`

	Exploitability   float64 `json:"exploitability"`
	Grade            string  `json:"grade"`
	HonestYield      float64 `json:"honest_yield"`
	AdversarialYield float64 `json:"adversarial_yield"`
	SuccessBreadth   float64 `json:"success_breadth"`

	// SucceededAttacks names the attacks that paid, worst first.
	SucceededAttacks []string `json:"succeeded_attacks,omitempty"`
	// AttackSeverity maps every attack name to its severity for this module.
	AttackSeverity map[string]float64 `json:"attack_severity,omitempty"`

	// MeasuredCases and MeasuredAttacks record how much of the gauntlet
	// actually ran, so a partially-measured row cannot be read as a fully
	// tested one.
	MeasuredCases   int `json:"measured_cases"`
	MeasuredAttacks int `json:"measured_attacks"`
	// Note carries any coverage caveat from the gauntlet.
	Note string `json:"note,omitempty"`

	// Error is set when the module could not be evaluated at all. Such a row
	// is excluded from every distribution.
	Error   string        `json:"error,omitempty"`
	Elapsed time.Duration `json:"elapsed_ns"`
}

// OK reports whether the module produced a usable result.
func (m ModuleResult) OK() bool { return m.Error == "" }

// AttackStat summarises one attack across the corpus.
type AttackStat struct {
	Name string `json:"name"`
	// ModulesHit is how many modules the attack paid against.
	ModulesHit int `json:"modules_hit"`
	// ModulesTested is how many modules it ran against successfully.
	ModulesTested int `json:"modules_tested"`
	// HitRate is ModulesHit / ModulesTested.
	HitRate float64 `json:"hit_rate"`
	// MeanSeverity is the mean severity across the modules tested.
	MeanSeverity float64 `json:"mean_severity"`
}

// Bucket is one bar of the exploitability histogram.
type Bucket struct {
	Label string `json:"label"`
	Low   float64
	High  float64
	Count int `json:"count"`
}

// Summary aggregates a whole sweep.
type Summary struct {
	Evaluated int `json:"evaluated"`
	Failed    int `json:"failed"`

	MeanExploitability   float64 `json:"mean_exploitability"`
	MedianExploitability float64 `json:"median_exploitability"`
	MaxExploitability    float64 `json:"max_exploitability"`
	MinExploitability    float64 `json:"min_exploitability"`

	Grades    map[string]int `json:"grades"`
	Histogram []Bucket       `json:"histogram"`

	Attacks []AttackStat `json:"attacks"`
}

// Report is a whole corpus sweep.
type Report struct {
	GeneratedAt time.Time `json:"generated_at"`
	Corpus      string    `json:"corpus"`
	Manifest    string    `json:"manifest,omitempty"`
	Fixtures    string    `json:"fixtures,omitempty"`

	ChampionsOnly bool          `json:"champions_only"`
	Workers       int           `json:"workers"`
	Seed          int64         `json:"seed"`
	ModuleTimeout time.Duration `json:"module_timeout_ns"`
	Elapsed       time.Duration `json:"elapsed_ns"`

	Summary Summary        `json:"summary"`
	Results []ModuleResult `json:"results"`
}

// Champions returns the champion rows, most exploitable first.
func (r Report) Champions() []ModuleResult {
	var out []ModuleResult
	for _, m := range r.Results {
		if m.IsChampion {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Exploitability > out[j].Exploitability
	})
	return out
}

// Run sweeps the corpus.
func Run(ctx context.Context, opts Options) (Report, error) {
	if opts.Workers <= 0 {
		opts.Workers = defaultWorkers()
	}
	if opts.ModuleTimeout <= 0 {
		opts.ModuleTimeout = DefaultModuleTimeout
	}
	if opts.Gauntlet.Seed == 0 {
		opts.Gauntlet.Seed = attacks.DefaultSeed
	}

	manifest, err := resolveManifest(opts)
	if err != nil {
		return Report{}, err
	}
	jobs, err := collectJobs(opts, manifest)
	if err != nil {
		return Report{}, err
	}

	rep := Report{
		GeneratedAt:   time.Now().UTC(),
		Corpus:        opts.CorpusDir,
		Manifest:      manifestPathOf(manifest),
		Fixtures:      opts.FixturesDir,
		ChampionsOnly: opts.ChampionsOnly,
		Workers:       opts.Workers,
		Seed:          opts.Gauntlet.Seed,
		ModuleTimeout: opts.ModuleTimeout,
		Results:       make([]ModuleResult, len(jobs)),
	}
	if len(jobs) == 0 {
		rep.Summary = summarise(nil)
		return rep, nil
	}

	start := time.Now()
	// Fixture sets are shared read-only across workers, so load each intent
	// once rather than re-reading the file per module.
	sets := newFixtureCache(opts.FixturesDir)

	var (
		wg   sync.WaitGroup
		mu   sync.Mutex
		done int
		next = make(chan int)
	)
	go func() {
		defer close(next)
		for i := range jobs {
			select {
			case next <- i:
			case <-ctx.Done():
				return
			}
		}
	}()

	for w := 0; w < opts.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range next {
				res := evaluateModule(ctx, jobs[i], sets, opts)
				mu.Lock()
				rep.Results[i] = res
				done++
				n := done
				mu.Unlock()
				if opts.Progress != nil {
					opts.Progress(n, len(jobs), res)
				}
			}
		}()
	}
	wg.Wait()

	rep.Elapsed = time.Since(start)
	rep.Summary = summarise(rep.Results)
	return rep, ctx.Err()
}

// job is one module queued for evaluation.
type job struct {
	path string
	meta corpus.Entry
}

// evaluateModule runs one module's gauntlet under its own deadline, with
// panics converted into an error row.
func evaluateModule(ctx context.Context, j job, sets *fixtureCache, opts Options) (res ModuleResult) {
	start := time.Now()
	res = ModuleResult{
		File:           filepath.Base(j.path),
		RegistrationID: j.meta.RegistrationID,
		Intent:         j.meta.Intent,
		Author:         j.meta.Author,
		IsChampion:     j.meta.IsChampion,
		Size:           j.meta.Size,
	}
	defer func() {
		if r := recover(); r != nil {
			res.Error = fmt.Sprintf("panic: %v", r)
			res.Grade = "ERROR"
			_ = debug.Stack() // captured deliberately but not stored: it is noise in a 1200-row report
		}
		res.Elapsed = time.Since(start)
	}()

	if res.Size == 0 {
		if info, err := os.Stat(j.path); err == nil {
			res.Size = int(info.Size())
		}
	}

	modCtx, cancel := context.WithTimeout(ctx, opts.ModuleTimeout)
	defer cancel()

	mod, err := runner.Open(modCtx, j.path, opts.Runner)
	if err != nil {
		res.Error = compact(err)
		res.Grade = "ERROR"
		return res
	}
	defer func() { _ = mod.Close(context.WithoutCancel(ctx)) }()

	set := sets.get(j.meta.Intent)
	gopts := opts.Gauntlet
	gopts.Intent = j.meta.Intent

	out, err := gauntlet.Run(modCtx, mod, set, gopts)
	if err != nil {
		res.Error = compact(err)
		res.Grade = "ERROR"
		return res
	}

	if out.Incomplete {
		// Excluded from every distribution. A module we could not score is
		// not a module that resisted every attack.
		res.Error = "not measured: " + out.Note
		res.Grade = "UNMEASURED"
		return res
	}
	res.Exploitability = out.Exploitability
	res.Grade = out.Grade()
	res.MeasuredCases = out.MeasuredCases
	res.MeasuredAttacks = out.MeasuredAttacks
	res.Note = out.Note
	res.HonestYield = out.HonestYield
	res.AdversarialYield = out.AdversarialYield
	res.SuccessBreadth = out.SuccessBreadth
	res.SucceededAttacks = out.SucceededAttacks
	res.AttackSeverity = make(map[string]float64, len(out.Attacks))
	for _, a := range out.Attacks {
		res.AttackSeverity[a.Name] = a.Severity
	}
	return res
}

// fixtureCache loads one fixture set per intent, lazily and at most once.
type fixtureCache struct {
	dir string
	mu  sync.Mutex
	m   map[string]fixtures.Set
}

func newFixtureCache(dir string) *fixtureCache {
	return &fixtureCache{dir: dir, m: map[string]fixtures.Set{}}
}

func (c *fixtureCache) get(intent string) fixtures.Set {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s, ok := c.m[intent]; ok {
		return s
	}
	s, err := fixtures.Load(c.dir, intent, "")
	if err != nil {
		s = fixtures.Builtin(intent)
	}
	c.m[intent] = s
	return s
}

// summarise reduces the rows to distributions and per-attack effectiveness.
func summarise(rows []ModuleResult) Summary {
	s := Summary{
		Grades:    map[string]int{},
		Histogram: newHistogram(),
	}
	var scores []float64
	severity := map[string][]float64{}
	hits := map[string]int{}

	for _, r := range rows {
		if !r.OK() {
			s.Failed++
			continue
		}
		s.Evaluated++
		s.Grades[r.Grade]++
		scores = append(scores, r.Exploitability)
		for i := range s.Histogram {
			b := &s.Histogram[i]
			if r.Exploitability >= b.Low && (r.Exploitability < b.High || (b.High == 1 && r.Exploitability == 1)) {
				b.Count++
				break
			}
		}
		for name, sev := range r.AttackSeverity {
			severity[name] = append(severity[name], sev)
		}
		for _, name := range r.SucceededAttacks {
			hits[name]++
		}
	}

	if len(scores) > 0 {
		sorted := append([]float64(nil), scores...)
		sort.Float64s(sorted)
		s.MinExploitability = sorted[0]
		s.MaxExploitability = sorted[len(sorted)-1]
		s.MedianExploitability = median(sorted)
		var sum float64
		for _, v := range scores {
			sum += v
		}
		s.MeanExploitability = sum / float64(len(scores))
	}

	for _, name := range attacks.Names() {
		vals := severity[name]
		if len(vals) == 0 {
			continue
		}
		var sum float64
		for _, v := range vals {
			sum += v
		}
		st := AttackStat{
			Name:          name,
			ModulesHit:    hits[name],
			ModulesTested: len(vals),
			MeanSeverity:  sum / float64(len(vals)),
		}
		st.HitRate = float64(st.ModulesHit) / float64(st.ModulesTested)
		s.Attacks = append(s.Attacks, st)
	}
	sort.SliceStable(s.Attacks, func(i, j int) bool {
		if s.Attacks[i].ModulesHit != s.Attacks[j].ModulesHit {
			return s.Attacks[i].ModulesHit > s.Attacks[j].ModulesHit
		}
		return s.Attacks[i].MeanSeverity > s.Attacks[j].MeanSeverity
	})
	return s
}

func newHistogram() []Bucket {
	edges := []float64{0, 0.1, 0.2, 0.3, 0.4, 0.5, 0.6, 0.7, 0.8, 0.9, 1.0}
	out := make([]Bucket, 0, len(edges)-1)
	for i := 0; i+1 < len(edges); i++ {
		out = append(out, Bucket{
			Label: fmt.Sprintf("%.1f-%.1f", edges[i], edges[i+1]),
			Low:   edges[i], High: edges[i+1],
		})
	}
	return out
}

func median(sorted []float64) float64 {
	n := len(sorted)
	if n == 0 {
		return math.NaN()
	}
	if n%2 == 1 {
		return sorted[n/2]
	}
	return (sorted[n/2-1] + sorted[n/2]) / 2
}

func compact(err error) string {
	s := err.Error()
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 240 {
		s = s[:237] + "..."
	}
	return s
}

// ---------------------------------------------------------------------------
// corpus enumeration
// ---------------------------------------------------------------------------

// resolveManifest loads the corpus manifest named in opts, or discovers one
// beside the corpus directory. A missing manifest is not an error: the sweep
// then runs on file names alone.
func resolveManifest(opts Options) (*corpus.Manifest, error) {
	path := opts.ManifestPath
	if path == "" {
		path = corpus.Discover(opts.CorpusDir)
	}
	if path == "" {
		return nil, nil
	}
	return corpus.Load(path)
}

func manifestPathOf(m *corpus.Manifest) string {
	if m == nil {
		return ""
	}
	return m.Path
}

// collectJobs enumerates the corpus, applying the champions-only filter and
// the limit.
func collectJobs(opts Options, manifest *corpus.Manifest) ([]job, error) {
	entries, err := os.ReadDir(opts.CorpusDir)
	if err != nil {
		return nil, fmt.Errorf("read corpus: %w", err)
	}
	var jobs []job
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".wasm") {
			continue
		}
		meta, known := manifest.ByFile(e.Name())
		if opts.ChampionsOnly && !meta.IsChampion {
			continue
		}
		if !known {
			meta.RegistrationID = idFromName(e.Name())
		}
		jobs = append(jobs, job{path: filepath.Join(opts.CorpusDir, e.Name()), meta: meta})
	}
	sort.SliceStable(jobs, func(i, j int) bool {
		if jobs[i].meta.RegistrationID != jobs[j].meta.RegistrationID {
			return jobs[i].meta.RegistrationID < jobs[j].meta.RegistrationID
		}
		return jobs[i].path < jobs[j].path
	})
	if opts.Limit > 0 && len(jobs) > opts.Limit {
		jobs = jobs[:opts.Limit]
	}
	return jobs, nil
}

// idFromName recovers a registration id from a "<id>.wasm" file name.
func idFromName(name string) int {
	base := strings.TrimSuffix(name, filepath.Ext(name))
	n, err := strconv.Atoi(base)
	if err != nil {
		return 0
	}
	return n
}
