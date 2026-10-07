// Package testmod embeds a minimal, hand-written Telegraph scoring module so
// that the runner, gates and gauntlet packages can be tested against a real
// WASM binary rather than a mock.
//
// The source is mini.wat next to this file; mini.wasm is built from it with
// `wasm-tools parse mini.wat -o mini.wasm` and checked in so that the test
// suite needs no external toolchain.
//
// The module implements the protocol ABI honestly (zero imports, exported
// memory, alloc/dealloc/rank_answer, blank answer scores exactly 0) and scores
// a common-prefix ratio. The first byte of the question selects a
// misbehaviour, which is how the tests reach the failure paths:
//
//	'N'  return NaN
//	'B'  return 2.5, outside [0, 1]
//	'X'  trap
//	'L'  loop forever
package testmod

import _ "embed"

//go:embed mini.wasm
var mini []byte

// Question prefixes that switch the fixture module into a misbehaviour.
const (
	// ModeNaN makes rank_answer return NaN.
	ModeNaN = "N"
	// ModeOutOfRange makes rank_answer return 2.5.
	ModeOutOfRange = "B"
	// ModeTrap makes rank_answer execute unreachable.
	ModeTrap = "X"
	// ModeHang makes rank_answer spin until its deadline.
	ModeHang = "L"
)

// Bytes returns a copy of the fixture module's binary.
func Bytes() []byte {
	out := make([]byte, len(mini))
	copy(out, mini)
	return out
}
