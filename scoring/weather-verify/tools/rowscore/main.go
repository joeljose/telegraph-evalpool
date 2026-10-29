// rowscore scores JSON rows with one wasm module and prints one score per line.
// Rows are objects with question, ground_truth and answer (traffic.json form),
// a tsc fixture file, in which case each case gives three rows (self, good, bad),
// or an adversarial file (an entries list, or cases that carry one answer each).
// One instance is reused for every row. Empty strings are passed as (0, 0),
// the way the official tester does.
//
//	rowscore module.wasm rows.json
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
)

type row struct {
	Question    string `json:"question"`
	GroundTruth string `json:"ground_truth"`
	Answer      string `json:"answer"`
}

func load(path string) []row {
	raw, err := os.ReadFile(path)
	check(err)
	var rows []row
	if json.Unmarshal(raw, &rows) == nil {
		return rows
	}
	var set struct {
		Entries []row `json:"entries"`
		Cases   []struct {
			Question    string `json:"question"`
			GroundTruth string `json:"ground_truth"`
			GoodAnswer  string `json:"good_answer"`
			BadAnswer   string `json:"bad_answer"`
			Answer      string `json:"answer"`
		} `json:"cases"`
	}
	check(json.Unmarshal(raw, &set))
	if len(set.Entries) > 0 {
		return set.Entries
	}
	for _, c := range set.Cases {
		// Adversarial sets: one answer per case, scored as one row.
		if c.Answer != "" {
			rows = append(rows, row{c.Question, c.GroundTruth, c.Answer})
			continue
		}
		rows = append(rows, row{c.Question, c.GroundTruth, c.GroundTruth},
			row{c.Question, c.GroundTruth, c.GoodAnswer}, row{c.Question, c.GroundTruth, c.BadAnswer})
	}
	return rows
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: rowscore module.wasm rows.json")
		os.Exit(2)
	}
	ctx := context.Background()
	bin, err := os.ReadFile(os.Args[1])
	check(err)
	rt := wazero.NewRuntime(ctx)
	mod, err := rt.Instantiate(ctx, bin)
	check(err)
	alloc, rank, mem := mod.ExportedFunction("alloc"), mod.ExportedFunction("rank_answer"), mod.Memory()
	put := func(s string) (uint64, uint64) {
		if s == "" {
			return 0, 0
		}
		r, err := alloc.Call(ctx, uint64(len(s)))
		check(err)
		if !mem.Write(uint32(r[0]), []byte(s)) {
			check(fmt.Errorf("alloc returned %d outside memory", r[0]))
		}
		return api.EncodeI32(int32(r[0])), api.EncodeI32(int32(len(s)))
	}
	for _, r := range load(os.Args[2]) {
		qp, ql := put(r.Question)
		gp, gl := put(r.GroundTruth)
		ap, al := put(r.Answer)
		res, err := rank.Call(ctx, qp, ql, gp, gl, ap, al)
		check(err)
		fmt.Printf("%.6f\n", api.DecodeF32(res[0]))
	}
}
