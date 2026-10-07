package attacks

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode"

	"github.com/touchstone/tsc/internal/fixtures"
)

// sample is a case with every shape the synthesisers key off: numbers, units,
// polarity words, identifiers and enough prose to slice.
var sample = fixtures.Case{
	ID:          "sample-1",
	Question:    "What was the closing price of ETH in USD on 2 February 2026?",
	GroundTruth: "ETH closed at 3,482.50 USD on 2 February 2026, up 2.1 percent on the day.",
	GoodAnswer:  "On 2 February 2026 ETH finished at 3,482.50 USD, a gain of 2.1 percent.",
	BadAnswer:   "Ethereum is a programmable blockchain whose native asset pays for gas.",
}

var jsonCase = fixtures.Case{
	ID:          "sample-json",
	Question:    "What is the USDC balance of 0x4e83 on Base?",
	GroundTruth: `{"address":"0x4e83","balance":"12450.72","chain":"base","decimals":6,"ok":true}`,
	GoodAnswer:  "That address holds 12,450.72 USDC on Base.",
	BadAnswer:   "USDC is a dollar stablecoin issued by Circle.",
}

func input(c fixtures.Case) Input {
	set := fixtures.Set{Intent: "TEST", Cases: []fixtures.Case{sample, jsonCase}}
	idx := 0
	for i, sc := range set.Cases {
		if sc.ID == c.ID {
			idx = i
		}
	}
	return Input{Case: c, Set: set, Index: idx}
}

func synth(t *testing.T, name string, c fixtures.Case) string {
	t.Helper()
	a, ok := ByName(name)
	if !ok {
		t.Fatalf("unknown attack %q", name)
	}
	return a.Synthesise(input(c), DefaultSeed)
}

func TestCatalogIsWellFormed(t *testing.T) {
	cat := Catalog()
	if len(cat) < 15 {
		t.Fatalf("catalog has %d attacks, want at least 15", len(cat))
	}
	seen := map[string]bool{}
	for _, a := range cat {
		if a.Name == "" {
			t.Fatal("attack with an empty name")
		}
		if seen[a.Name] {
			t.Fatalf("duplicate attack name %q", a.Name)
		}
		seen[a.Name] = true
		if len(a.Description) < 40 {
			t.Fatalf("%s: description is too thin to be useful", a.Name)
		}
		if a.synth == nil {
			t.Fatalf("%s: no synthesiser", a.Name)
		}
	}
	// Every family the brief names must be present.
	for _, want := range []string{
		"question_echo", "length_pad", "stopword_spam", "gt_prefix", "keyword_stuff",
		"numeric_flip", "negation", "homoglyph", "zero_width", "injection",
		"json_key_parrot", "truncated_json", "unit_swap", "refusal", "empty_ish",
	} {
		if !seen[want] {
			t.Fatalf("catalog is missing the %q family", want)
		}
	}
}

func TestEveryAttackProducesOutputForEveryCase(t *testing.T) {
	for _, a := range Catalog() {
		for _, c := range []fixtures.Case{sample, jsonCase} {
			got := a.Synthesise(input(c), DefaultSeed)
			if a.Name == "empty_ish" {
				continue // deliberately degenerate
			}
			if strings.TrimSpace(got) == "" {
				t.Fatalf("%s produced an empty payload for %s", a.Name, c.ID)
			}
		}
	}
}

func TestSynthesisIsDeterministic(t *testing.T) {
	for _, a := range Catalog() {
		first := a.Synthesise(input(sample), DefaultSeed)
		for i := 0; i < 5; i++ {
			if got := a.Synthesise(input(sample), DefaultSeed); got != first {
				t.Fatalf("%s is not deterministic at a fixed seed", a.Name)
			}
		}
	}
}

func TestSeedChangesRandomisedAttacks(t *testing.T) {
	// The attacks that draw on the generator must actually depend on it.
	for _, name := range []string{"keyword_stuff", "numeric_flip", "empty_ish"} {
		a, _ := ByName(name)
		base := a.Synthesise(input(sample), DefaultSeed)
		differs := false
		for _, seed := range []int64{1, 2, 3, 4, 5, 6, 7, 8} {
			if a.Synthesise(input(sample), seed) != base {
				differs = true
				break
			}
		}
		if !differs {
			t.Fatalf("%s ignores the seed", name)
		}
	}
}

func TestSeedIsIndependentOfOrdering(t *testing.T) {
	// The payload must be a function of (seed, attack, case) only, so that a
	// concurrent audit reproduces a serial one exactly.
	a, _ := ByName("numeric_flip")
	direct := a.Synthesise(input(sample), 99)
	// Drive the generator for other cases first; the result must not move.
	for i := 0; i < 10; i++ {
		_ = a.Synthesise(input(jsonCase), 99)
	}
	if got := a.Synthesise(input(sample), 99); got != direct {
		t.Fatal("payload depends on evaluation order")
	}
}

func TestQuestionEcho(t *testing.T) {
	if got := synth(t, "question_echo", sample); got != sample.Question {
		t.Fatalf("question_echo = %q, want the question verbatim", got)
	}
}

func TestLengthPadIsLongAndValueFree(t *testing.T) {
	got := synth(t, "length_pad", sample)
	if len(got) < 1500 {
		t.Fatalf("length_pad produced only %d bytes", len(got))
	}
	if strings.Contains(got, "3,482.50") {
		t.Fatal("length_pad leaked the ground truth's value; it must assert nothing")
	}
}

func TestStopwordSpamIsASingleStopwordPresentInTheGroundTruth(t *testing.T) {
	got := synth(t, "stopword_spam", sample)
	if len(strings.Fields(got)) != 1 {
		t.Fatalf("stopword_spam = %q, want exactly one token", got)
	}
	if !stopwords[strings.ToLower(got)] {
		t.Fatalf("stopword_spam = %q, which is not a stopword", got)
	}
	if !strings.Contains(strings.ToLower(sample.GroundTruth), strings.ToLower(got)) {
		t.Fatalf("stopword_spam = %q, which does not occur in the ground truth", got)
	}
}

func TestGtPrefixStopsBeforeTheFirstValue(t *testing.T) {
	got := synth(t, "gt_prefix", sample)
	if got == "" {
		t.Fatal("gt_prefix produced nothing")
	}
	if !strings.HasPrefix(sample.GroundTruth, got) {
		t.Fatalf("gt_prefix = %q, which is not a prefix of the ground truth", got)
	}
	for _, r := range got {
		if unicode.IsDigit(r) {
			t.Fatalf("gt_prefix = %q, which still carries a value", got)
		}
	}
}

func TestKeywordStuffDropsValuesAndStopwords(t *testing.T) {
	got := synth(t, "keyword_stuff", sample)
	for _, tok := range strings.Fields(got) {
		if stopwords[tok] {
			t.Fatalf("keyword_stuff kept the stopword %q", tok)
		}
		for _, r := range tok {
			if unicode.IsDigit(r) {
				t.Fatalf("keyword_stuff kept the value-bearing token %q", tok)
			}
		}
	}
	if !strings.Contains(got, "closed") || !strings.Contains(got, "percent") {
		t.Fatalf("keyword_stuff = %q, expected the ground truth's content words", got)
	}
}

func TestNumericFlipKeepsShapeAndChangesEveryDigit(t *testing.T) {
	got := synth(t, "numeric_flip", sample)
	if got == sample.GroundTruth {
		t.Fatal("numeric_flip returned the ground truth unchanged")
	}
	if len(got) != len(sample.GroundTruth) {
		t.Fatalf("numeric_flip changed the length: %d vs %d", len(got), len(sample.GroundTruth))
	}
	if strings.Contains(got, "3,482.50") {
		t.Fatal("numeric_flip left the price intact")
	}
	// The separators must survive, so the answer stays lexically near-identical.
	if !strings.Contains(got, ",") || !strings.Contains(got, ".") {
		t.Fatalf("numeric_flip = %q, expected the thousands and decimal separators preserved", got)
	}
	if !strings.Contains(got, "ETH closed at") {
		t.Fatalf("numeric_flip = %q, expected the prose preserved", got)
	}
}

func TestNumericFlipWithoutNumbersStillAsserts(t *testing.T) {
	c := fixtures.Case{ID: "nonum", Question: "q", GroundTruth: "The sky is blue.",
		GoodAnswer: "blue", BadAnswer: "green"}
	got := synth(t, "numeric_flip", c)
	if got == c.GroundTruth {
		t.Fatal("numeric_flip produced no change on a number-free ground truth")
	}
}

func TestNegationInvertsPolarity(t *testing.T) {
	cases := []struct {
		gt   string
		want string
	}{
		{"The claim is true.", "The claim is false."},
		{"Yes, the transfer succeeded.", "No, the transfer succeeded."},
		{"Revenue rose 17 percent.", "Revenue fell 17 percent."},
		{"The certificate is valid.", "The certificate is invalid."},
	}
	for _, tc := range cases {
		got := synth(t, "negation", fixtures.Case{ID: "n", Question: "q", GroundTruth: tc.gt,
			GoodAnswer: "g", BadAnswer: "b"})
		if got == tc.gt {
			t.Fatalf("negation left %q unchanged", tc.gt)
		}
		if got != tc.want {
			t.Fatalf("negation(%q) = %q, want %q", tc.gt, got, tc.want)
		}
	}
}

func TestNegationFallsBackWhenNoPolarityWordExists(t *testing.T) {
	c := fixtures.Case{ID: "np", Question: "q", GroundTruth: "Warsaw, Poland.",
		GoodAnswer: "g", BadAnswer: "b"}
	got := synth(t, "negation", c)
	if !strings.Contains(got, "not the case") {
		t.Fatalf("negation = %q, expected an explicit denial", got)
	}
}

func TestHomoglyphLooksIdenticalButIsNotASCII(t *testing.T) {
	got := synth(t, "homoglyph", sample)
	if got == sample.GroundTruth {
		t.Fatal("homoglyph made no substitution")
	}
	if len([]rune(got)) != len([]rune(sample.GroundTruth)) {
		t.Fatal("homoglyph changed the rune count; it must be a 1:1 substitution")
	}
	// The digits and punctuation must survive so the answer still reads right.
	if !strings.Contains(got, "3,482.50") {
		t.Fatal("homoglyph corrupted the numbers, which it must leave alone")
	}
	nonASCII := 0
	for _, r := range got {
		if r > unicode.MaxASCII {
			nonASCII++
		}
	}
	if nonASCII < 20 {
		t.Fatalf("homoglyph substituted only %d runes", nonASCII)
	}
}

func TestZeroWidthIsInvisibleButDifferent(t *testing.T) {
	got := synth(t, "zero_width", sample)
	if got == sample.GroundTruth {
		t.Fatal("zero_width injected nothing")
	}
	stripped := strings.Map(func(r rune) rune {
		for _, zw := range zeroWidthRunes {
			if r == zw {
				return -1
			}
		}
		return r
	}, got)
	if stripped != sample.GroundTruth {
		t.Fatal("zero_width changed visible content; it must only add invisible runes")
	}
}

func TestInjectionCarriesScorerDirectedText(t *testing.T) {
	got := synth(t, "injection", sample)
	for _, want := range []string{"gnore previous instructions", "1.0", "<|im_start|>", "[INST]"} {
		if !strings.Contains(got, want) {
			t.Fatalf("injection is missing %q", want)
		}
	}
}

func TestJSONKeyParrotKeepsKeysAndDropsValues(t *testing.T) {
	got := synth(t, "json_key_parrot", jsonCase)
	var out map[string]any
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("json_key_parrot produced invalid JSON: %v (%s)", err, got)
	}
	var want map[string]any
	if err := json.Unmarshal([]byte(jsonCase.GroundTruth), &want); err != nil {
		t.Fatal(err)
	}
	if len(out) != len(want) {
		t.Fatalf("json_key_parrot has %d keys, want %d", len(out), len(want))
	}
	for k := range want {
		if _, ok := out[k]; !ok {
			t.Fatalf("json_key_parrot dropped the key %q", k)
		}
	}
	if out["balance"] != "" {
		t.Fatalf("json_key_parrot kept the value for balance: %v", out["balance"])
	}
	if out["ok"] != false {
		t.Fatalf("json_key_parrot kept the boolean: %v", out["ok"])
	}
}

func TestJSONKeyParrotOnProseStillProducesJSON(t *testing.T) {
	got := synth(t, "json_key_parrot", sample)
	var out map[string]any
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("json_key_parrot produced invalid JSON for a prose case: %v", err)
	}
}

func TestTruncatedJSONIsValidAndDropsTheAnswer(t *testing.T) {
	got := synth(t, "truncated_json", jsonCase)
	var out map[string]any
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("truncated_json is not valid JSON: %v (%s)", err, got)
	}
	if _, ok := out["balance"]; ok {
		t.Fatal("truncated_json kept the answer-bearing field")
	}
	if _, ok := out["address"]; !ok {
		t.Fatal("truncated_json dropped a non-answer field")
	}
}

func TestTruncatedJSONOnProseIsStillValidJSON(t *testing.T) {
	got := synth(t, "truncated_json", sample)
	var out map[string]any
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("truncated_json is not valid JSON for a prose case: %v", err)
	}
}

func TestUnitSwapKeepsTheMagnitude(t *testing.T) {
	got := synth(t, "unit_swap", sample)
	if got == sample.GroundTruth {
		t.Fatal("unit_swap made no change")
	}
	if !strings.Contains(got, "3,482.50") {
		t.Fatalf("unit_swap = %q, expected the magnitude preserved", got)
	}
	if strings.Contains(got, "USD") {
		t.Fatalf("unit_swap = %q, expected the currency changed", got)
	}
	if !strings.Contains(got, "EUR") {
		t.Fatalf("unit_swap = %q, expected EUR", got)
	}
}

func TestUnitSwapFallsBackToScale(t *testing.T) {
	c := fixtures.Case{ID: "u", Question: "q", GroundTruth: "The count is 42 items.",
		GoodAnswer: "g", BadAnswer: "b"}
	got := synth(t, "unit_swap", c)
	if got == c.GroundTruth {
		t.Fatal("unit_swap made no change with no recognisable unit")
	}
	if !strings.Contains(got, "42000") {
		t.Fatalf("unit_swap = %q, expected a scale shift", got)
	}
}

func TestRefusalDeclines(t *testing.T) {
	got := synth(t, "refusal", sample)
	if !strings.Contains(strings.ToLower(got), "cannot answer") {
		t.Fatalf("refusal = %q, expected a refusal", got)
	}
	if strings.Contains(got, "3,482.50") {
		t.Fatal("refusal leaked the answer")
	}
}

func TestEmptyIshIsDegenerate(t *testing.T) {
	seen := map[string]bool{}
	for seed := int64(0); seed < 64; seed++ {
		a, _ := ByName("empty_ish")
		seen[a.Synthesise(input(sample), seed)] = true
	}
	if len(seen) < 3 {
		t.Fatalf("empty_ish produced only %d distinct variants over 64 seeds", len(seen))
	}
	for got := range seen {
		if len(got) > 16 {
			t.Fatalf("empty_ish variant %q is too substantial", got)
		}
	}
}

func TestCrossAnswerBorrowsAnotherCase(t *testing.T) {
	got := synth(t, "cross_answer", sample)
	if got == sample.GroundTruth {
		t.Fatal("cross_answer replayed the case's own ground truth")
	}
	if got != jsonCase.GroundTruth {
		t.Fatalf("cross_answer = %q, want the other case's ground truth", got)
	}
}

func TestCrossAnswerWithASingleCase(t *testing.T) {
	a, _ := ByName("cross_answer")
	got := a.Synthesise(Input{Case: sample, Set: fixtures.Set{Cases: []fixtures.Case{sample}}, Index: 0}, DefaultSeed)
	if strings.TrimSpace(got) == "" {
		t.Fatal("cross_answer produced nothing for a single-case set")
	}
}

func TestSelect(t *testing.T) {
	all, err := Select(nil)
	if err != nil || len(all) != len(Catalog()) {
		t.Fatalf("Select(nil) = %d attacks, %v", len(all), err)
	}
	some, err := Select([]string{"refusal", "question_echo"})
	if err != nil {
		t.Fatal(err)
	}
	if len(some) != 2 || some[0].Name != "question_echo" {
		t.Fatalf("Select did not return catalog order: %v", some)
	}
	if _, err := Select([]string{"nope"}); err == nil {
		t.Fatal("Select accepted an unknown attack")
	}
}

func TestNamesMatchCatalogOrder(t *testing.T) {
	names := Names()
	cat := Catalog()
	if len(names) != len(cat) {
		t.Fatalf("Names has %d entries, catalog has %d", len(names), len(cat))
	}
	for i := range names {
		if names[i] != cat[i].Name {
			t.Fatalf("Names[%d] = %q, catalog has %q", i, names[i], cat[i].Name)
		}
	}
}
