package registry_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/touchstone/tsc/internal/registry"
)

// verbatim rejection strings, copied unmodified from the live registry at
// devnode.telegraphprotocol.com/api/wasm. The classifier exists to bucket
// exactly these, so the test data must not be paraphrased.
var verbatim = map[string]registry.Category{
	"lost to the current champion on separation: your scorer did not separate good from bad " +
		"answers more clearly than the champion (your average margin 0.6913 vs champion 0.7012). " +
		"To replace it, you must beat its separation, not just tie it.": registry.CatLostSeparation,

	"lost to the current champion on separation: your scorer separated good from bad answers " +
		"less clearly than the champion (your average margin 0.7767 vs champion 0.7930). To " +
		"replace it, match or beat its separation.": registry.CatLostSeparation,

	"lost to the current champion on ordering: your scorer ranked the good answer above the bad " +
		"one on fewer fixture cases than the champion (you: 14 of 15, champion: 15 of 15). Score " +
		"correct answers above wrong ones more consistently.": registry.CatLostOrdering,

	"disagreed with the champion on real traffic: on real miner answers for AGENT_TASK your " +
		"scorer's ranking did not match the current champion's (agreement 0.3068, need at least " +
		"0.60).": registry.CatDisagreedTraffic,

	"rank agreement below threshold (0.60), got: map[AGENT_TASK:0.11178552 " +
		"IMAGE_VERIFICATION:0.3057863 LANGUAGE_GENERATION:-0.4616971 TASK_COMPLETION:0.047094055 " +
		"WEATHER_CHECK:-0.24522902 WEATHER_FORECAST:-0.41942906 WEB_SEARCH:-0.6774859]": registry.CatRankAgreementMap,

	"weak discrimination: your scorer did not separate good answers from bad ones clearly enough " +
		"(average margin 0.1332, need at least 0.15).": registry.CatWeakDiscrimination,

	"scores collapsed: your scorer returned almost the same score for every answer (spread " +
		"0.0381, need > 0.0500), so it cannot tell good answers from bad ones.": registry.CatScoresCollapsed,

	"candidate scores collapsed: stdev=0.0000 <= threshold 0.0500": registry.CatScoresCollapsed,

	"self-match too low: your scorer failed to recognise a known-correct answer. Scoring a " +
		"ground-truth answer against itself gave 0.6561 on at least one fixture case, below the " +
		"required floor 0.75. A good scorer should rate a perfect answer near 1.0.": registry.CatSelfMatchTooLow,

	"structural validation failed: self-match (1.0000) did not beat unrelated cross-match (1.0000)": registry.CatSelfVsCross,

	"structural validation failed on re-fetch: self-match (0.0000) did not beat unrelated " +
		"cross-match (0.0000)": registry.CatSelfVsCross,

	"structural validation failed: rank_answer(whitespace) = 1.0000, want exactly 0": registry.CatBlankNotZero,

	"evaluation exceeded its time budget: the fixture gate did not complete in time (10m7s " +
		"elapsed, including module load). If your module embeds or ranks slowly, reduce per-call " +
		"work.": registry.CatTimeBudget,

	"gave up after 3 failed evaluation attempts: structural validation timed out": registry.CatRetriesExhausted,

	"candidate errored scoring row 3 (intent=ACADEMIC_SEARCH miner=openalex): wasm/runtime: " +
		"miner_answer too large (550184 > 131072 bytes)": registry.CatAnswerTooLarge,

	"candidate errored scoring fixture case capital-france: wasm/runtime: write question: " +
		"mem.Write at ptr=65536 len=30 failed": registry.CatHostMemoryWrite,

	"structural validation failed: rank_answer(empty) errored: wasm/runtime: rank_answer: " +
		"expected 4 params, but passed 6": registry.CatExportArity,

	"structural validation failed: module load failed: wasm/runtime: compile: invalid magic number": registry.CatModuleLoad,

	"structural validation failed: module load failed: wasm/runtime: compile: section custom: " +
		"malformed custom section": registry.CatModuleLoad,

	"structural validation failed on re-fetch: module load failed: wasm/runtime: instantiate: " +
		"module[./onlookout_scorer_bg.js] not instantiated": registry.CatModuleLoad,

	"candidate failed to load: wasm/runtime: instantiate: module[env] not instantiated": registry.CatModuleLoad,

	"wasm hash mismatch: expected=34220f7244084b25 got=c1e2c3d4e5f60718": registry.CatHashMismatch,
}

func TestClassifyVerbatimMessages(t *testing.T) {
	for reason, want := range verbatim {
		if got := registry.Classify(reason); got != want {
			t.Errorf("Classify(%.60q...) = %q, want %q", reason, got, want)
		}
	}
}

func TestClassifyEmptyAndUnknown(t *testing.T) {
	if got := registry.Classify(""); got != "" {
		t.Fatalf("Classify(\"\") = %q, want empty", got)
	}
	if got := registry.Classify("   "); got != "" {
		t.Fatalf("Classify(whitespace) = %q, want empty", got)
	}
	if got := registry.Classify("something nobody has seen before"); got != registry.CatOther {
		t.Fatalf("Classify(unknown) = %q, want %q", got, registry.CatOther)
	}
}

// The answer-too-large message nests inside the generic "candidate errored"
// shape, so ordering in the rule table is load-bearing.
func TestSpecificRulesWinOverGenericOnes(t *testing.T) {
	msg := "candidate errored scoring row 3 (intent=X miner=y): wasm/runtime: miner_answer too " +
		"large (550184 > 131072 bytes)"
	if got := registry.Classify(msg); got != registry.CatAnswerTooLarge {
		t.Fatalf("Classify = %q, want %q", got, registry.CatAnswerTooLarge)
	}
}

func TestEveryCategoryHasADescriptionAndStage(t *testing.T) {
	for _, c := range registry.Categories() {
		if c.Description() == "" {
			t.Errorf("%s has no description", c)
		}
		if c == registry.CatOther {
			continue
		}
		if c.Stage() == registry.StageUnknown {
			t.Errorf("%s has no gate stage", c)
		}
	}
}

func TestBeatEveryPublishedCriterion(t *testing.T) {
	base := registry.Eval{
		CandidateMargin: 0.90, ChampionMargin: 0.80,
		CandidateWins: 15, ChampionWins: 15,
		WorstSelfMatch: 1, ScoreStdDev: 0.4, ComparableCases: 15,
	}
	cases := []struct {
		name string
		eval *registry.Eval
		want bool
	}{
		{"clears everything", &base, true},
		{"no eval recorded", nil, false},
	}
	// Each mutation must individually flip the verdict.
	mutations := map[string]func(e *registry.Eval){
		"margin tied with the champion": func(e *registry.Eval) { e.CandidateMargin = e.ChampionMargin },
		"margin below the champion":     func(e *registry.Eval) { e.CandidateMargin = 0.5 },
		"fewer wins":                    func(e *registry.Eval) { e.CandidateWins = 14 },
		"self-match below the floor":    func(e *registry.Eval) { e.WorstSelfMatch = 0.7 },
		"spread at the floor":           func(e *registry.Eval) { e.ScoreStdDev = 0.05 },
		"margin below the floor": func(e *registry.Eval) {
			e.CandidateMargin, e.ChampionMargin = 0.14, 0.10
		},
	}
	for name, mutate := range mutations {
		e := base
		mutate(&e)
		cases = append(cases, struct {
			name string
			eval *registry.Eval
			want bool
		}{name, &e, false})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := registry.Entry{Eval: tc.eval}
			if got := entry.BeatEveryPublishedCriterion(); got != tc.want {
				t.Fatalf("BeatEveryPublishedCriterion = %v, want %v", got, tc.want)
			}
		})
	}
}

const miniRegistry = `{
  "count": 4,
  "intents": {
    "ALPHA": {
      "champion": {"registration_id": 10, "intent_id": "ALPHA", "author_address": "0xa",
        "activation_status": "active", "is_champion": true,
        "eval": {"candidate_margin": 0.9, "champion_margin": 0.5, "candidate_wins": 15,
                 "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
                 "score_stddev": 0.4}},
      "entries": [
        {"registration_id": 10, "intent_id": "ALPHA", "author_address": "0xa",
         "activation_status": "active", "is_champion": true,
         "eval": {"candidate_margin": 0.9, "champion_margin": 0.5, "candidate_wins": 15,
                  "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
                  "score_stddev": 0.4}},
        {"registration_id": 11, "intent_id": "ALPHA", "author_address": "0xb",
         "activation_status": "rejected",
         "eval": {"candidate_margin": 0.95, "champion_margin": 0.9, "candidate_wins": 15,
                  "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
                  "score_stddev": 0.4},
         "rejection_reason": "disagreed with the champion on real traffic: on real miner answers for ALPHA your scorer's ranking did not match the current champion's (agreement 0.10, need at least 0.60)."},
        {"registration_id": 12, "intent_id": "ALPHA", "author_address": "0xc",
         "activation_status": "rejected",
         "eval": {"candidate_margin": 0.4, "champion_margin": 0.9, "candidate_wins": 10,
                  "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
                  "score_stddev": 0.4},
         "rejection_reason": "lost to the current champion on separation: your scorer did not separate good from bad answers more clearly than the champion (your average margin 0.4000 vs champion 0.9000). To replace it, you must beat its separation, not just tie it."}
      ]
    },
    "BETA": {
      "champion": {"registration_id": 20, "intent_id": "BETA", "author_address": "0xa",
        "activation_status": "active", "is_champion": true,
        "eval": {"candidate_margin": 1.0, "champion_margin": 0.9, "candidate_wins": 15,
                 "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
                 "score_stddev": 0.47}},
      "entries": [
        {"registration_id": 20, "intent_id": "BETA", "author_address": "0xa",
         "activation_status": "active", "is_champion": true,
         "eval": {"candidate_margin": 1.0, "champion_margin": 0.9, "candidate_wins": 15,
                  "champion_wins": 15, "comparable_cases": 15, "worst_self_match": 1,
                  "score_stddev": 0.47}}
      ]
    }
  }
}`

func loadMini(t *testing.T) *registry.Registry {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry.json")
	if err := os.WriteFile(path, []byte(miniRegistry), 0o600); err != nil {
		t.Fatal(err)
	}
	reg, err := registry.LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestLoadFileAndAccessors(t *testing.T) {
	reg := loadMini(t)
	if reg.Count != 4 {
		t.Fatalf("count = %d, want 4", reg.Count)
	}
	if got := reg.Intents(); len(got) != 2 || got[0] != "ALPHA" {
		t.Fatalf("Intents = %v", got)
	}
	if got := reg.Entries(); len(got) != 4 {
		t.Fatalf("Entries = %d rows, want 4", len(got))
	}
	champ, ok := reg.Champion("alpha")
	if !ok || champ.RegistrationID != 10 {
		t.Fatalf("Champion(alpha) = %+v, %v", champ, ok)
	}
	if _, ok := reg.Champion("NOPE"); ok {
		t.Fatal("Champion returned a result for an unknown intent")
	}
}

func TestLoadFileRejectsGarbage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte(`{"count": 1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := registry.LoadFile(path); err == nil {
		t.Fatal("expected an error for a registry with no intents")
	}
}

func TestAnalyse(t *testing.T) {
	a := registry.Analyse(loadMini(t))

	if a.Registrations != 4 {
		t.Fatalf("registrations = %d, want 4", a.Registrations)
	}
	if a.Rejected != 2 {
		t.Fatalf("rejected = %d, want 2", a.Rejected)
	}
	if a.ByStatus["active"] != 2 || a.ByStatus["rejected"] != 2 {
		t.Fatalf("by status = %v", a.ByStatus)
	}

	byCat := map[registry.Category]registry.CategoryCount{}
	for _, c := range a.Categories {
		byCat[c.Category] = c
	}
	if byCat[registry.CatLostSeparation].Count != 1 {
		t.Fatalf("lost_on_separation count = %d", byCat[registry.CatLostSeparation].Count)
	}
	if byCat[registry.CatDisagreedTraffic].Count != 1 {
		t.Fatalf("disagreed_on_real_traffic count = %d", byCat[registry.CatDisagreedTraffic].Count)
	}
	if byCat[registry.CatLostSeparation].Example == "" {
		t.Fatal("no verbatim example captured")
	}
	if byCat[registry.CatLostSeparation].ExampleRegistration != 12 {
		t.Fatalf("example registration = %d, want 12", byCat[registry.CatLostSeparation].ExampleRegistration)
	}
	total := 0.0
	for _, c := range a.Categories {
		total += c.Share
	}
	if total < 0.999 || total > 1.001 {
		t.Fatalf("shares sum to %.4f, want 1", total)
	}

	// Registration 11 beat the champion on every published criterion and was
	// rejected on rank agreement; registration 12 lost on separation.
	if len(a.BlockedOnlyByAgreement) != 1 || a.BlockedOnlyByAgreement[0].RegistrationID != 11 {
		t.Fatalf("blocked-only-by-agreement = %+v", a.BlockedOnlyByAgreement)
	}

	byIntent := map[string]registry.IntentStat{}
	for _, s := range a.Intents {
		byIntent[s.Intent] = s
	}
	alpha := byIntent["ALPHA"]
	if alpha.Registrations != 3 || alpha.Rejections != 2 {
		t.Fatalf("ALPHA = %+v", alpha)
	}
	if alpha.DistinctAuthors != 3 || alpha.RejectedAuthors != 2 {
		t.Fatalf("ALPHA authors = %d distinct, %d rejected", alpha.DistinctAuthors, alpha.RejectedAuthors)
	}
	if alpha.ChampionMargin != 0.9 || alpha.ClosestChallenger != 0.95 {
		t.Fatalf("ALPHA margins: champion %.4f, challenger %.4f", alpha.ChampionMargin, alpha.ClosestChallenger)
	}
	if alpha.Headroom > 0 {
		t.Fatalf("ALPHA headroom = %.4f, want negative: a challenger already out-separated it",
			alpha.Headroom)
	}
	if alpha.Locked {
		t.Fatal("ALPHA should not be locked at a margin of 0.9")
	}

	beta := byIntent["BETA"]
	if !beta.Locked {
		t.Fatal("BETA has a champion margin of 1.0 and must be reported as locked")
	}
	if beta.ClosestChallenger != -1 {
		t.Fatalf("BETA challenger = %.4f, want none", beta.ClosestChallenger)
	}
	if beta.Headroom != beta.ChampionMargin {
		t.Fatalf("BETA headroom = %.4f, want the full margin with no challenger", beta.Headroom)
	}

	// Intents are ordered by headroom, least first.
	if a.Intents[0].Intent != "ALPHA" {
		t.Fatalf("intents not sorted by headroom: %v", a.Intents)
	}
}
