//go:build df267lab

package main

// Lab of DF267: DF267_STORE has Open English WordNet as a dataset (DF267_GRAPH) with its sheet (DF267_SHEET) and an index of the sheet's vectors; DF267_Q questions as float32. Answers go to DF267_OUT, and
// testing-harnesses/deep-frontier/DF267/code/judge.py says from the source file and the vectors alone what they should have been.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const df267WN = "https://globalwordnet.github.io/schemas/wn#"

func TestDF267LabHybrid(t *testing.T) {
	s := must2(OpenStoreShared(os.Getenv("DF267_STORE")))
	defer s.Close()
	raw := must2(os.ReadFile(os.Getenv("DF267_Q")))
	out := must2(os.Create(os.Getenv("DF267_OUT")))
	defer out.Close()
	var qs []string
	for i := 0; i < len(raw); i += 4 * 384 {
		v := make([]float32, 384)
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(raw[i+4*j:]))
		}
		qs = append(qs, string(must2(json.Marshal(string(must2(json.Marshal(v)))))))
	}
	from := map[string]SQLFrom{"g": {Records: os.Getenv("DF267_GRAPH")}, "s": {Records: os.Getenv("DF267_SHEET")}}
	below := func(root string) string {
		return `SELECT id FROM GRAPH_TABLE (g MATCH p = ANY SHORTEST (a IS iri)-[IS "` + df267WN + `hypernym"]->{0,20}(b WHERE b._key = '` + root + `') COLUMNS (a._id AS id))`
	}
	pos := func(x string) string {
		return `SELECT id FROM GRAPH_TABLE (g MATCH (a IS iri)-[IS "` + df267WN + `partOfSpeech"]->(b WHERE b._key = '` + df267WN + x + `') COLUMNS (a._id AS id))`
	}
	en := "https://en-word.net/id/oewn-"
	sets := [][2]string{{"canine", below(en + "02085998-n")}, {"animal", below(en + "00015568-n")}, {"artifact", below(en + "00022119-n")}, {"adverb", pos("adverb")}, {"noun", pos("noun")}, {"all", ""}}
	for _, set := range sets {
		if only := os.Getenv("DF267_SETS"); only != "" && !slices.Contains(strings.Split(only, ","), set[0]) {
			continue
		}
		for _, way := range []string{"", " APPROXIMATE EFFORT 64", " APPROXIMATE EFFORT 256", "only"} {
			var ms []float64
			how := ""
			for round := range 3 {
				for i, q := range qs {
					among := ""
					if set[1] != "" {
						among = " AMONG (" + set[1] + ")"
					}
					req := &SQLRequest{SQL: "SELECT n._id, n.distance, s._key FROM NEAREST (s BY v TO $1 METRIC COSINE LIMIT 10" + way + " BOUND TO g" + among + ") n JOIN s ON s._id = n._id ORDER BY n.rank", From: from, Params: []json.RawMessage{json.RawMessage(q)}}
					if way == "only" { // the pattern alone
						if set[1] == "" {
							continue
						}
						req = &SQLRequest{SQL: "SELECT COUNT(DISTINCT id) FROM (" + set[1] + ") x", From: from}
					}
					at := time.Now()
					rows, _, stats, err := df267Ask(t, s, req)
					d := float64(time.Since(at).Microseconds()) / 1000
					mustOK(t, err)
					if round > 0 { // the first brings what is read into memory
						ms = append(ms, d)
					}
					if k := strings.Index(stats, `"op":"nearest","how":"`); k >= 0 {
						how, _, _ = strings.Cut(stats[k+22:], `"`)
					}
					if round == 0 {
						var ids []string
						for _, r := range rows {
							if len(r) == 3 {
								ids = append(ids, r[2].(string))
							}
						}
						must2(out.Write(append(must2(json.Marshal(map[string]any{"set": set[0], "way": way, "q": i, "ids": ids, "rows": rows[0][0]})), '\n')))
					}
				}
			}
			if len(ms) > 0 {
				slices.Sort(ms)
				fmt.Printf("%-9s %-24s p50 %7.2f ms  p95 %7.2f ms   %s\n", set[0], way, ms[len(ms)/2], ms[len(ms)*95/100], how)
			}
		}
	}
}

func df267Size(t *testing.T, dir string) (n int64) {
	mustOK(t, filepath.Walk(dir, func(_ string, i os.FileInfo, err error) error {
		if err == nil && i.Mode().IsRegular() {
			n += i.Size()
		}
		return nil
	}))
	return n
}

// Changes of a few quads: a new definition of one concept, alone, with the sheet in the same decision, and with the sheet brought along after 100 of them.
func TestDF267LabChanges(t *testing.T) {
	dir := os.Getenv("DF267_STORE") // a copy: it is written to
	s := must2(OpenStore(dir))
	defer s.Close()
	id, sheet := os.Getenv("DF267_GRAPH"), os.Getenv("DF267_SHEET")
	x := must2(s.TypedOpen(sheet, 0))
	var keys []string
	must2(x.Scan(TypedScan{Fields: []string{"_key"}, Limit: 1000}, func(r *TypedRow) error { keys = append(keys, string(r.Values[0].B)); return nil }))
	x.Close()
	show := func(what string, ms []float64, n int64) {
		slices.Sort(ms)
		fmt.Printf("%-36s p50 %7.2f ms  p95 %7.2f ms  %6.1f KB each\n", what, ms[len(ms)/2], ms[len(ms)*95/100], float64(n)/float64(len(ms))/1000)
	}
	n := 0
	run := func(what string, with []string) {
		var ms []float64
		size := df267Size(t, dir)
		for range 100 {
			n++
			c := keys[(n*37)%len(keys)]
			p := must2(ReadRDFPatch(strings.NewReader(fmt.Sprintf("TX .\nA <%s> <%sdefinition> _:d .\nA _:d <%svalue> \"changed %d\"@en .\nA <%s> <http://purl.org/dc/terms/modified> \"2027-01-02\"^^<%sdate> .\nTC .", c, df267WN, rdfSyntax, n, c, rdfXSD))))
			at := time.Now()
			must2(s.RDFApplyWith(t.Context(), id, p, with))
			ms = append(ms, float64(time.Since(at).Microseconds())/1000)
		}
		show(what, ms, df267Size(t, dir)-size)
	}
	for range 2 {
		run("dataset alone", nil)
		at := time.Now()
		did := must2(s.GraphSheetRefresh(t.Context(), sheet, 0))
		fmt.Printf("refresh after 100: %.1f ms, %d rows read, %d updated, %d vectors cleared\n", float64(time.Since(at).Microseconds())/1000, did.Read, did.Updated, did.Cleared)
		run("with the sheet in one decision", []string{sheet})
	}
	at := time.Now()
	fresh := must2(s.GraphSheetCreate(t.Context(), id, 0, func() *GraphSheet { _, d, _ := sheetOf(must2(s.RecordsRootAt(sheet, 0)).Note); return d }()))
	fmt.Printf("a sheet made anew: %.0f ms\n", float64(time.Since(at).Milliseconds()))
	a, _ := df267Rows(t, s, sheet)
	b, _ := df267Rows(t, s, fresh.Records)
	if len(a) != len(b) {
		t.Fatal(len(a), len(b))
	}
	for k := range a {
		if a[k] != b[k] {
			t.Fatal(k, a[k], b[k])
		}
	}
	fmt.Println("rows equal to those of a sheet made anew:", len(a))
	// A head that is open answers as before, and history is read.
	at = time.Now()
	lines := 0
	d := must2(s.RDFOpen(id, 2))
	mustOK(t, d.Quads(t.Context(), RDFPattern{P: &RDFTerm{Kind: rdfIRI, Value: df267WN + "definition"}, S: &RDFTerm{Kind: rdfIRI, Value: keys[37]}}, func(*RDFQuad) error { lines++; return nil }))
	d.Close()
	fmt.Printf("a pattern of generation 2: %d quads, %.2f ms\n", lines, float64(time.Since(at).Microseconds())/1000)
}
