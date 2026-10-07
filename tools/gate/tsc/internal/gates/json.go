package gates

import (
	"encoding/json"
	"math"
)

// JSON has no way to spell NaN or infinity, and encoding/json refuses to
// invent one. Several gate metrics are legitimately NaN - a self-match that
// could not be measured, a correlation that was skipped - so they are encoded
// as null instead. The marshallers below use the embedded-alias idiom: the
// outer, shallower field shadows the embedded one of the same JSON name.

// nullable renders a float that JSON can hold, or nil for one it cannot.
func nullable(f float64) *float64 {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return nil
	}
	return &f
}

// MarshalJSON encodes an Evaluation, writing unmeasurable statistics as null.
func (e Evaluation) MarshalJSON() ([]byte, error) {
	type alias Evaluation
	return json.Marshal(struct {
		alias
		WorstSelfMatch *float64 `json:"worst_self_match"`
		ScoreStdDev    *float64 `json:"score_stddev"`
		Margin         *float64 `json:"margin"`
	}{
		alias:          alias(e),
		WorstSelfMatch: nullable(e.WorstSelfMatch),
		ScoreStdDev:    nullable(e.ScoreStdDev),
		Margin:         nullable(e.Margin),
	})
}

// MarshalJSON encodes Metrics, writing unmeasurable statistics as null.
func (m Metrics) MarshalJSON() ([]byte, error) {
	type alias Metrics
	return json.Marshal(struct {
		alias
		WorstSelfMatch  *float64 `json:"worst_self_match"`
		ScoreStdDev     *float64 `json:"score_stddev"`
		CandidateMargin *float64 `json:"candidate_margin"`
		ChampionMargin  *float64 `json:"champion_margin"`
		Spearman        *float64 `json:"spearman"`
	}{
		alias:           alias(m),
		WorstSelfMatch:  nullable(m.WorstSelfMatch),
		ScoreStdDev:     nullable(m.ScoreStdDev),
		CandidateMargin: nullable(m.CandidateMargin),
		ChampionMargin:  nullable(m.ChampionMargin),
		Spearman:        nullable(m.Spearman),
	})
}

// MarshalJSON encodes an IntentAgreement, writing a skipped correlation as
// null rather than as a misleading zero.
func (ia IntentAgreement) MarshalJSON() ([]byte, error) {
	type alias IntentAgreement
	return json.Marshal(struct {
		alias
		Rho *float64 `json:"rho"`
	}{alias: alias(ia), Rho: nullable(ia.Rho)})
}

// MarshalJSON encodes a Comparison, writing an undefined correlation as null.
func (c Comparison) MarshalJSON() ([]byte, error) {
	type alias Comparison
	return json.Marshal(struct {
		alias
		Spearman *float64 `json:"spearman"`
	}{alias: alias(c), Spearman: nullable(c.Spearman)})
}
