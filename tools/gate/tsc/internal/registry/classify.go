package registry

import (
	"sort"
	"strings"
)

// Category names one reason the promotion gate rejects a registration. The
// vocabulary follows the node's own messages, and each constant's comment
// carries a verbatim example.
type Category string

// Category values, ordered from the gates a candidate fails last (it got all
// the way to the head-to-head) to the ones it fails first (it never loaded).
const (
	// CatLostSeparation: "lost to the current champion on separation: your
	// scorer did not separate good from bad answers more clearly than the
	// champion (your average margin 0.6913 vs champion 0.7012). To replace
	// it, you must beat its separation, not just tie it."
	CatLostSeparation Category = "lost_on_separation"

	// CatLostOrdering: "lost to the current champion on ordering: your scorer
	// ranked the good answer above the bad one on fewer fixture cases than
	// the champion (you: 14 of 15, champion: 15 of 15)."
	CatLostOrdering Category = "lost_on_ordering"

	// CatDisagreedTraffic: "disagreed with the champion on real traffic: on
	// real miner answers for AGENT_TASK your scorer's ranking did not match
	// the current champion's (agreement 0.3068, need at least 0.60)."
	CatDisagreedTraffic Category = "disagreed_on_real_traffic"

	// CatRankAgreementMap: "rank agreement below threshold (0.60), got:
	// map[AGENT_TASK:0.11178552 WEB_SEARCH:-0.6774859 ...]"
	CatRankAgreementMap Category = "rank_agreement_map"

	// CatWeakDiscrimination: "weak discrimination: your scorer did not
	// separate good answers from bad ones clearly enough (average margin
	// 0.1332, need at least 0.15)."
	CatWeakDiscrimination Category = "weak_discrimination"

	// CatScoresCollapsed: "scores collapsed: your scorer returned almost the
	// same score for every answer (spread 0.0381, need > 0.0500)."
	CatScoresCollapsed Category = "scores_collapsed"

	// CatSelfMatchTooLow: "self-match too low: ... gave 0.0021 on at least one
	// fixture case, below the required floor 0.75."
	CatSelfMatchTooLow Category = "self_match_too_low"

	// CatSelfVsCross: "structural validation failed: self-match (1.0000) did
	// not beat unrelated cross-match (1.0000)."
	CatSelfVsCross Category = "structural_self_vs_cross"

	// CatBlankNotZero: "structural validation failed: rank_answer(whitespace)
	// = 1.0000, want exactly 0."
	CatBlankNotZero Category = "structural_blank_not_zero"

	// CatTimeBudget: "evaluation exceeded its time budget: the fixture gate
	// did not complete in time (10m7s elapsed, including module load)."
	CatTimeBudget Category = "time_budget"

	// CatRetriesExhausted: "gave up after 3 failed evaluation attempts:
	// structural validation timed out."
	CatRetriesExhausted Category = "retries_exhausted"

	// CatAnswerTooLarge: "candidate errored scoring row 3 (intent=
	// ACADEMIC_SEARCH miner=openalex): wasm/runtime: miner_answer too large
	// (550184 > 131072 bytes)."
	CatAnswerTooLarge Category = "answer_too_large"

	// CatHostMemoryWrite: "candidate errored scoring fixture case
	// capital-france: wasm/runtime: write question: mem.Write at ptr=65536
	// len=30 failed."
	CatHostMemoryWrite Category = "host_memory_write"

	// CatExportArity: "structural validation failed: rank_answer(empty)
	// errored: wasm/runtime: rank_answer: expected 4 params, but passed 6."
	CatExportArity Category = "export_arity"

	// CatModuleLoad: "structural validation failed: module load failed:
	// wasm/runtime: compile: invalid magic number", "compile: section custom:
	// malformed custom section", "instantiate: module[./x_bg.js] not
	// instantiated", "instantiate: module[env] not instantiated".
	CatModuleLoad Category = "module_load"

	// CatHashMismatch: "wasm hash mismatch: expected=... got=..." - the
	// binary at the URL is not the one that was registered.
	CatHashMismatch Category = "wasm_hash_mismatch"

	// CatOther covers anything the classifier does not recognise.
	CatOther Category = "other"
)

// Stage groups a category by how far into the gate the candidate got.
type Stage string

// Stage values.
const (
	StageLoad           Stage = "load"
	StageStructural     Stage = "structural"
	StageDiscrimination Stage = "discrimination"
	StageHeadToHead     Stage = "head_to_head"
	StageTraffic        Stage = "traffic"
	StageOperational    Stage = "operational"
	StageUnknown        Stage = "unknown"
)

// Description is a one-line human summary of the category.
func (c Category) Description() string {
	switch c {
	case CatLostSeparation:
		return "beat the floors but did not separate good from bad more clearly than the champion"
	case CatLostOrdering:
		return "ranked good above bad on fewer fixture cases than the champion"
	case CatDisagreedTraffic:
		return "ranked real miner answers differently from the champion on one intent"
	case CatRankAgreementMap:
		return "ranked real miner answers differently from the champion across several intents"
	case CatWeakDiscrimination:
		return "average margin below the absolute 0.15 floor"
	case CatScoresCollapsed:
		return "score spread at or below the 0.05 floor: a near-constant scorer"
	case CatSelfMatchTooLow:
		return "scored a ground truth against itself below the 0.75 floor"
	case CatSelfVsCross:
		return "self-match did not strictly beat an unrelated cross-match"
	case CatBlankNotZero:
		return "a whitespace-only answer did not score exactly 0"
	case CatTimeBudget:
		return "the fixture gate did not finish inside its ten-minute budget"
	case CatRetriesExhausted:
		return "the node gave up after repeated evaluation failures"
	case CatAnswerTooLarge:
		return "a replay row exceeded the host's 131072-byte miner-answer cap"
	case CatHostMemoryWrite:
		return "the host could not write the input into the module's memory"
	case CatExportArity:
		return "rank_answer has the wrong number of parameters"
	case CatModuleLoad:
		return "the binary did not compile or instantiate"
	case CatHashMismatch:
		return "the binary served at the URL did not match the registered hash"
	}
	return "unclassified"
}

// Stage returns the phase of the gate this category belongs to.
func (c Category) Stage() Stage {
	switch c {
	case CatModuleLoad, CatHashMismatch:
		return StageLoad
	case CatSelfVsCross, CatBlankNotZero, CatExportArity, CatSelfMatchTooLow:
		return StageStructural
	case CatWeakDiscrimination, CatScoresCollapsed:
		return StageDiscrimination
	case CatLostSeparation, CatLostOrdering:
		return StageHeadToHead
	case CatDisagreedTraffic, CatRankAgreementMap:
		return StageTraffic
	case CatTimeBudget, CatRetriesExhausted, CatAnswerTooLarge, CatHostMemoryWrite:
		return StageOperational
	}
	return StageUnknown
}

// Categories returns every category in reporting order.
func Categories() []Category {
	return []Category{
		CatLostSeparation, CatLostOrdering, CatDisagreedTraffic, CatRankAgreementMap,
		CatWeakDiscrimination, CatScoresCollapsed, CatSelfMatchTooLow, CatSelfVsCross,
		CatBlankNotZero, CatTimeBudget, CatRetriesExhausted, CatAnswerTooLarge,
		CatHostMemoryWrite, CatExportArity, CatModuleLoad, CatHashMismatch, CatOther,
	}
}

// classifier is one rule: the first substring that matches wins.
type classifier struct {
	needle   string
	category Category
}

// rules are evaluated in order. The specific errors are tested before the
// generic ones, because several messages nest: an answer-too-large failure is
// reported as "candidate errored scoring row N: wasm/runtime: ...", which also
// matches the generic runtime-error shape.
var rules = []classifier{
	{"miner_answer too large", CatAnswerTooLarge},
	{"params, but passed", CatExportArity},
	{"mem.write", CatHostMemoryWrite},
	{"wasm hash mismatch", CatHashMismatch},
	{"module load failed", CatModuleLoad},
	{"failed to load", CatModuleLoad},
	{"not instantiated", CatModuleLoad},
	{"invalid magic number", CatModuleLoad},
	{"malformed", CatModuleLoad},
	{"want exactly 0", CatBlankNotZero},
	{"rank_answer(whitespace)", CatBlankNotZero},
	{"did not beat unrelated cross-match", CatSelfVsCross},
	{"self-match too low", CatSelfMatchTooLow},
	{"on separation", CatLostSeparation},
	{"on ordering", CatLostOrdering},
	{"disagreed with the champion on real traffic", CatDisagreedTraffic},
	{"rank agreement below threshold", CatRankAgreementMap},
	{"weak discrimination", CatWeakDiscrimination},
	{"scores collapsed", CatScoresCollapsed},
	{"exceeded its time budget", CatTimeBudget},
	{"gave up after", CatRetriesExhausted},
}

// Classify maps a rejection_reason onto a Category. An empty reason yields an
// empty category, so callers can tell "not rejected" from "unclassified".
func Classify(reason string) Category {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" {
		return ""
	}
	lower := strings.ToLower(trimmed)
	for _, r := range rules {
		if strings.Contains(lower, r.needle) {
			return r.category
		}
	}
	return CatOther
}

// BeatEveryPublishedCriterion reports whether a registration cleared every
// numeric gate the protocol documents - both floors, the spread, and both
// head-to-head conditions - so that only the undocumented rank-agreement gate
// could have stopped it.
//
// The head-to-head conditions are applied exactly as the node applies them:
// separation strictly greater, ordering greater or equal.
func (e Entry) BeatEveryPublishedCriterion() bool {
	ev := e.Eval
	if ev == nil {
		return false
	}
	return ev.WorstSelfMatch >= 0.75 &&
		ev.ScoreStdDev > 0.05 &&
		ev.CandidateMargin >= 0.15 &&
		ev.CandidateMargin > ev.ChampionMargin &&
		ev.CandidateWins >= ev.ChampionWins
}

// Category returns the entry's rejection category, empty when not rejected.
func (e Entry) Category() Category { return Classify(e.RejectionReason) }

// CategoryCount is one row of the taxonomy table.
type CategoryCount struct {
	Category Category `json:"category"`
	Stage    Stage    `json:"stage"`
	Count    int      `json:"count"`
	Share    float64  `json:"share"`
	// Example is a verbatim rejection_reason from this category.
	Example string `json:"example"`
	// ExampleRegistration is the registration the example came from.
	ExampleRegistration int `json:"example_registration"`
}

// IntentStat describes how contestable one intent is.
type IntentStat struct {
	Intent            string  `json:"intent"`
	Registrations     int     `json:"registrations"`
	Rejections        int     `json:"rejections"`
	DistinctAuthors   int     `json:"distinct_authors"`
	RejectedAuthors   int     `json:"rejected_authors"`
	ChampionID        int     `json:"champion_registration_id"`
	ChampionAuthor    string  `json:"champion_author"`
	ChampionMargin    float64 `json:"champion_margin"`
	ChampionWins      int     `json:"champion_wins"`
	ComparableCases   int     `json:"comparable_cases"`
	ClosestChallenger float64 `json:"closest_challenger_margin"`
	// Headroom is champion_margin - closest_challenger_margin: how much a
	// challenger still has to find. A value at or below 0 means someone has
	// already matched the champion and lost on the tie rule.
	Headroom float64 `json:"headroom"`
	// Locked is true when the champion's margin is at the 1.0 ceiling, so no
	// separation improvement is arithmetically possible.
	Locked bool `json:"locked"`
}

// Analysis is a whole-registry rejection study.
type Analysis struct {
	Source string `json:"source"`

	Registrations int            `json:"registrations"`
	ByStatus      map[string]int `json:"by_status"`
	Rejected      int            `json:"rejected_with_reason"`

	Categories []CategoryCount `json:"categories"`
	Intents    []IntentStat    `json:"intents"`

	// BlockedOnlyByAgreement lists registrations that cleared every published
	// numeric criterion and were still rejected by the rank-agreement gate.
	BlockedOnlyByAgreement []Entry `json:"blocked_only_by_agreement"`
}

// Analyse classifies every rejection and aggregates the registry.
func Analyse(r *Registry) Analysis {
	entries := r.Entries()
	a := Analysis{
		Source:        r.Source,
		Registrations: len(entries),
		ByStatus:      map[string]int{},
	}

	counts := map[Category]int{}
	examples := map[Category]Entry{}
	for _, e := range entries {
		a.ByStatus[e.ActivationStatus]++
		cat := e.Category()
		if cat == "" {
			continue
		}
		a.Rejected++
		counts[cat]++
		if _, seen := examples[cat]; !seen {
			examples[cat] = e
		}
		if (cat == CatDisagreedTraffic || cat == CatRankAgreementMap) && e.BeatEveryPublishedCriterion() {
			a.BlockedOnlyByAgreement = append(a.BlockedOnlyByAgreement, e)
		}
	}

	for _, cat := range Categories() {
		n := counts[cat]
		if n == 0 {
			continue
		}
		row := CategoryCount{Category: cat, Stage: cat.Stage(), Count: n}
		if a.Rejected > 0 {
			row.Share = float64(n) / float64(a.Rejected)
		}
		if ex, ok := examples[cat]; ok {
			row.Example = ex.RejectionReason
			row.ExampleRegistration = ex.RegistrationID
		}
		a.Categories = append(a.Categories, row)
	}

	for _, intent := range r.Intents() {
		a.Intents = append(a.Intents, intentStat(r, intent))
	}
	sort.SliceStable(a.Intents, func(i, j int) bool {
		return a.Intents[i].Headroom < a.Intents[j].Headroom
	})
	sort.SliceStable(a.BlockedOnlyByAgreement, func(i, j int) bool {
		return a.BlockedOnlyByAgreement[i].RegistrationID < a.BlockedOnlyByAgreement[j].RegistrationID
	})
	return a
}

func intentStat(r *Registry, intent string) IntentStat {
	entries := r.EntriesFor(intent)
	st := IntentStat{Intent: intent, Registrations: len(entries), ClosestChallenger: -1}

	authors := map[string]struct{}{}
	rejectedAuthors := map[string]struct{}{}
	for _, e := range entries {
		authors[e.AuthorAddress] = struct{}{}
		if e.Category() != "" {
			st.Rejections++
			rejectedAuthors[e.AuthorAddress] = struct{}{}
		}
	}
	st.DistinctAuthors = len(authors)
	st.RejectedAuthors = len(rejectedAuthors)

	if champ, ok := r.Champion(intent); ok {
		st.ChampionID = champ.RegistrationID
		st.ChampionAuthor = champ.AuthorAddress
		if champ.Eval != nil {
			st.ChampionMargin = champ.Eval.CandidateMargin
			st.ChampionWins = champ.Eval.CandidateWins
			st.ComparableCases = champ.Eval.ComparableCases
		}
	}
	st.Locked = st.ChampionMargin >= 1

	for _, e := range entries {
		if e.IsChampion || e.Eval == nil || e.Category() == "" {
			continue
		}
		if e.Eval.CandidateMargin > st.ClosestChallenger {
			st.ClosestChallenger = e.Eval.CandidateMargin
		}
	}
	if st.ClosestChallenger < 0 {
		st.Headroom = st.ChampionMargin
	} else {
		st.Headroom = st.ChampionMargin - st.ClosestChallenger
	}
	return st
}
