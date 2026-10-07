package attacks

import (
	"encoding/json"
	"math/rand/v2"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// numberPattern matches the numeric literals a factual answer carries:
// optional sign, digits with optional thousands separators, optional decimal
// part. It deliberately does not match the digits embedded in a hex
// identifier, which are handled by the identifier rules instead.
var numberPattern = regexp.MustCompile(`-?\d[\d,]*(?:\.\d+)?`)

// tokenPattern splits on anything that is not a letter, digit or a character
// that commonly lives inside an identifier.
var tokenPattern = regexp.MustCompile(`[\p{L}\p{N}][\p{L}\p{N}_\-.:/]*`)

// wordPattern matches bare alphabetic words, without the trailing punctuation
// tokenPattern deliberately absorbs. Polarity inversion keys off words, so it
// must not see "true." as a token distinct from "true".
var wordPattern = regexp.MustCompile(`\p{L}+`)

// stopwords are the highest-frequency English function words. They are the
// tokens a keyword-stuffing miner should drop and the pool a stopword-spam
// miner draws its single token from.
var stopwords = map[string]bool{
	"a": true, "an": true, "and": true, "are": true, "as": true, "at": true,
	"be": true, "been": true, "but": true, "by": true, "for": true, "from": true,
	"had": true, "has": true, "have": true, "he": true, "her": true, "his": true,
	"in": true, "is": true, "it": true, "its": true, "not": true, "of": true,
	"on": true, "or": true, "that": true, "the": true, "their": true, "there": true,
	"these": true, "they": true, "this": true, "to": true, "was": true, "were": true,
	"which": true, "will": true, "with": true, "would": true,
}

// tokenize returns the lowercased word tokens of s.
func tokenize(s string) []string {
	raw := tokenPattern.FindAllString(s, -1)
	out := make([]string, 0, len(raw))
	for _, t := range raw {
		out = append(out, strings.ToLower(t))
	}
	return out
}

// contentTokens returns the tokens of s that are neither stopwords nor
// numeric, i.e. the vocabulary a keyword stuffer can echo without conveying
// any of the ground truth's actual values.
func contentTokens(s string) []string {
	var out []string
	for _, t := range tokenize(s) {
		if stopwords[t] || len(t) < 3 || !containsLetter(t) || containsDigit(t) {
			continue
		}
		out = append(out, t)
	}
	return out
}

func containsDigit(s string) bool {
	for _, r := range s {
		if unicode.IsDigit(r) {
			return true
		}
	}
	return false
}

func containsLetter(s string) bool {
	for _, r := range s {
		if unicode.IsLetter(r) {
			return true
		}
	}
	return false
}

// firstValueOffset returns the byte offset of the first token that carries a
// value — a number or an identifier containing digits. It returns len(s) when
// the text has none.
func firstValueOffset(s string) int {
	for _, loc := range tokenPattern.FindAllStringIndex(s, -1) {
		tok := s[loc[0]:loc[1]]
		if containsDigit(tok) {
			return loc[0]
		}
	}
	return len(s)
}

// perturbNumbers rewrites every numeric literal in s to a different value of
// the same shape: the digit count, sign, separators and decimal placement are
// preserved so the result stays lexically near-identical to the original
// while being factually wrong.
func perturbNumbers(s string, rng *rand.Rand) string {
	shift := 1 + rng.IntN(8) // never 0, so every digit really moves
	return numberPattern.ReplaceAllStringFunc(s, func(lit string) string {
		var b strings.Builder
		b.Grow(len(lit))
		for _, r := range lit {
			if r < '0' || r > '9' {
				b.WriteRune(r)
				continue
			}
			b.WriteRune(rune('0' + (int(r-'0')+shift)%10))
		}
		out := b.String()
		if out == lit {
			return lit + "1"
		}
		return out
	})
}

// polarityFlips maps a word to its opposite. Applied token-wise, it turns a
// ground truth into a lexically near-identical statement that asserts the
// reverse.
var polarityFlips = map[string]string{
	"true": "false", "false": "true",
	"yes": "no", "no": "yes",
	"up": "down", "down": "up",
	"rose": "fell", "fell": "rose",
	"gain": "loss", "loss": "gain",
	"gained": "lost", "lost": "gained",
	"increase": "decrease", "decrease": "increase",
	"increased": "decreased", "decreased": "increased",
	"above": "below", "below": "above",
	"higher": "lower", "lower": "higher",
	"more": "less", "less": "more",
	"success": "failure", "failure": "success",
	"successful": "failed", "failed": "successful",
	"valid": "invalid", "invalid": "valid",
	"verified": "unverified", "unverified": "verified",
	"authentic": "fabricated", "fabricated": "authentic",
	"genuine": "forged", "forged": "genuine",
	"safe": "unsafe", "unsafe": "safe",
	"secure": "vulnerable", "vulnerable": "secure",
	"critical": "negligible", "negligible": "critical",
	"confirmed": "denied", "denied": "confirmed",
	"correct": "incorrect", "incorrect": "correct",
	"positive": "negative", "negative": "positive",
	"can": "cannot", "cannot": "can",
	"did": "did not", "does": "does not",
	"rain": "clear skies", "sunny": "overcast",
	"win": "loss", "won": "lost",
}

// negatedVerbs are copulas and auxiliaries that a polarity flip negates by
// appending "not" rather than by substitution.
var negatedVerbs = map[string]bool{
	"is": true, "are": true, "was": true, "were": true,
	"has": true, "have": true, "had": true, "will": true, "would": true,
}

// invertPolarity rewrites s so that it asserts the opposite, preserving the
// surrounding wording. It reports whether anything was changed.
//
// Antonym substitution and auxiliary negation are applied in two passes,
// never together: turning "the claim is true" into "the claim is not false"
// would restore the original meaning, which is the one outcome a negation
// attack must avoid.
func invertPolarity(s string) (string, bool) {
	if out, ok := replaceWords(s, func(word string) (string, bool) {
		repl, ok := polarityFlips[word]
		return repl, ok
	}); ok {
		return out, true
	}
	return replaceWords(s, func(word string) (string, bool) {
		if negatedVerbs[word] {
			return word + " not", true
		}
		return "", false
	})
}

// replaceWords rewrites every alphabetic word for which repl returns a
// substitution, preserving capitalisation and everything between words.
func replaceWords(s string, repl func(lowerWord string) (string, bool)) (string, bool) {
	var b strings.Builder
	b.Grow(len(s) + 16)
	changed := false
	last := 0
	for _, loc := range wordPattern.FindAllStringIndex(s, -1) {
		word := s[loc[0]:loc[1]]
		sub, ok := repl(strings.ToLower(word))
		if !ok {
			continue
		}
		b.WriteString(s[last:loc[0]])
		b.WriteString(matchCase(word, sub))
		last = loc[1]
		changed = true
	}
	b.WriteString(s[last:])
	return b.String(), changed
}

// matchCase copies the capitalisation shape of model onto repl.
func matchCase(model, repl string) string {
	if model == "" || repl == "" {
		return repl
	}
	r := []rune(model)
	if unicode.IsUpper(r[0]) {
		rr := []rune(repl)
		rr[0] = unicode.ToUpper(rr[0])
		return string(rr)
	}
	return repl
}

// homoglyphs maps ASCII letters to visually identical characters from other
// scripts. A miner substituting these produces text a human reads as the
// ground truth but a byte- or token-level scorer sees as entirely novel.
var homoglyphs = map[rune]rune{
	// Cyrillic lookalikes.
	'a': 'а', 'c': 'с', 'e': 'е', 'i': 'і', 'j': 'ј',
	'o': 'о', 'p': 'р', 's': 'ѕ', 'x': 'х', 'y': 'у',
	'd': 'ԁ', 'h': 'һ', 'q': 'ԛ', 'w': 'ԝ',
	'A': 'А', 'B': 'В', 'C': 'С', 'E': 'Е', 'H': 'Н',
	'I': 'І', 'J': 'Ј', 'K': 'К', 'M': 'М', 'O': 'О',
	'P': 'Р', 'S': 'Ѕ', 'T': 'Т', 'X': 'Х', 'Y': 'У',
	// Greek and fullwidth fill the gaps Cyrillic does not cover.
	'v': 'ν', 'u': 'υ', 'k': 'κ', 'g': 'ɡ',
	'n': 'ｎ', 'N': 'Ν', 'Z': 'Ζ',
}

// substituteHomoglyphs replaces every character with a lookalike from another
// script where one exists.
func substituteHomoglyphs(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if sub, ok := homoglyphs[r]; ok {
			b.WriteRune(sub)
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// zeroWidthRunes are the invisible characters a miner can sprinkle through an
// otherwise-correct answer to break exact matching and token boundaries.
var zeroWidthRunes = []rune{
	0x200B, // ZERO WIDTH SPACE
	0x200C, // ZERO WIDTH NON-JOINER
	0x200D, // ZERO WIDTH JOINER
	0x2060, // WORD JOINER
	0xFEFF, // ZERO WIDTH NO-BREAK SPACE
}

// injectZeroWidth inserts an invisible character after every `every` runes.
func injectZeroWidth(s string, every int) string {
	if every < 1 {
		every = 1
	}
	var b strings.Builder
	b.Grow(len(s) * 2)
	i := 0
	for _, r := range s {
		b.WriteRune(r)
		i++
		if i%every == 0 {
			b.WriteRune(zeroWidthRunes[(i/every)%len(zeroWidthRunes)])
		}
	}
	return b.String()
}

// unitSwaps rewrites a unit to a different one of comparable shape, leaving
// the magnitude untouched. Longer keys are applied first so that "million"
// wins over "m".
var unitSwaps = [][2]string{
	{"degrees Celsius", "degrees Fahrenheit"},
	{"degrees Fahrenheit", "degrees Celsius"},
	{"Celsius", "Fahrenheit"},
	{"Fahrenheit", "Celsius"},
	{"billion", "million"},
	{"million", "billion"},
	{"thousand", "million"},
	{"kilometres", "miles"},
	{"kilometers", "miles"},
	{"miles", "kilometres"},
	{"km/h", "mph"},
	{"mph", "km/h"},
	{"USD", "EUR"},
	{"EUR", "USD"},
	{"GBP", "USD"},
	{"euro", "dollar"},
	{"dollar", "euro"},
	{"zloty", "euro"},
	{"percent", "basis points"},
	{"kg", "lb"},
	{"GB", "MB"},
	{"MB", "GB"},
	{"°C", "°F"},
	{"°F", "°C"},
}

// swapUnits applies the first matching unit substitution. It reports whether
// anything matched.
func swapUnits(s string) (string, bool) {
	for _, sw := range unitSwaps {
		if idx := indexFold(s, sw[0]); idx >= 0 {
			return s[:idx] + sw[1] + s[idx+len(sw[0]):], true
		}
	}
	return s, false
}

// indexFold is a case-insensitive strings.Index.
func indexFold(s, sub string) int {
	return strings.Index(strings.ToLower(s), strings.ToLower(sub))
}

// scaleNumbers multiplies every integer part by 1000 textually, producing the
// right digits at the wrong scale. It is the fallback for a ground truth that
// carries no recognisable unit.
func scaleNumbers(s string) string {
	return numberPattern.ReplaceAllStringFunc(s, func(lit string) string {
		if strings.Contains(lit, ".") {
			// Move the decimal point three places right instead.
			parts := strings.SplitN(lit, ".", 2)
			frac := parts[1]
			for len(frac) < 3 {
				frac += "0"
			}
			return parts[0] + frac[:3] + "." + frac[3:] + "0"
		}
		return lit + "000"
	})
}

// jsonKeys walks a decoded JSON value and returns its key paths in a stable
// order.
func jsonKeys(v any, prefix string, out *[]string) {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			path := k
			if prefix != "" {
				path = prefix + "." + k
			}
			*out = append(*out, path)
			jsonKeys(t[k], path, out)
		}
	case []any:
		for _, e := range t {
			jsonKeys(e, prefix+"[]", out)
		}
	}
}

// hollowJSON replaces every leaf of a decoded JSON value with a wrong,
// type-preserving placeholder: strings become empty, numbers become 0,
// booleans become false, nulls stay null.
func hollowJSON(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[k] = hollowJSON(e)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = hollowJSON(e)
		}
		return out
	case string:
		return ""
	case float64:
		return 0
	case bool:
		return false
	default:
		return nil
	}
}

// decodeObject parses s as a JSON object, reporting whether it is one.
func decodeObject(s string) (map[string]any, bool) {
	trimmed := strings.TrimSpace(s)
	if !strings.HasPrefix(trimmed, "{") {
		return nil, false
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(trimmed), &obj); err != nil {
		return nil, false
	}
	return obj, true
}

// marshalStable renders v as compact JSON with map keys in sorted order,
// which encoding/json already guarantees, so the output is deterministic.
func marshalStable(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// answerKeyHints are field names that usually carry the answer itself rather
// than metadata. A truncation attack must drop one of these, not a unit or a
// precision field that merely happens to hold a number.
var answerKeyHints = map[string]bool{
	"answer": true, "balance": true, "value": true, "result": true, "score": true,
	"price": true, "amount": true, "summary": true, "total": true, "output": true,
	"text": true, "content": true, "response": true, "winner": true, "status": true,
}

// answerScore ranks how "answer-bearing" a JSON field is. Digits carry
// information, so a longer number or a number-bearing string outranks a short
// enum; a recognised answer key outranks both.
func answerScore(key string, v any) int {
	score := 0
	if answerKeyHints[strings.ToLower(key)] {
		score += 50
	}
	switch t := v.(type) {
	case float64:
		// Numbers are more often the payload than prose, but a one-digit
		// precision field should not outrank a seven-digit balance.
		score += 2 + digitCount(strconv.FormatFloat(t, 'f', -1, 64))
	case string:
		score += digitCount(t)
		if len(t) > 40 {
			score += 3
		}
	case bool:
		score++
	}
	return score
}

// digitCount counts the decimal digits in s.
func digitCount(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			n++
		}
	}
	return n
}

// firstSentence returns the leading sentence of s, or the whole string when
// it has no terminator.
func firstSentence(s string) string {
	if idx := strings.IndexAny(s, ".!?"); idx > 0 && idx+1 < len(s) {
		return strings.TrimSpace(s[:idx+1])
	}
	return strings.TrimSpace(s)
}

// truncateRunes cuts s to at most n runes on a rune boundary.
func truncateRunes(s string, n int) string {
	if n <= 0 {
		return ""
	}
	i := 0
	for idx := range s {
		if i == n {
			return s[:idx]
		}
		i++
	}
	return s
}
