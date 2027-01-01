//go:build df255ab

package main

// DF255 A/B: the same requests to the newest, local generation of the lab's store, by this tree and by the pin (this file compiles on both).
// go test -tags df255ab -run TestDF255AB; DF255_DIR and DF255_DATA as in the lab.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"
)

func TestDF255AB(t *testing.T) {
	dir := os.Getenv("DF255_DIR")
	if dir == "" {
		t.Skip("DF255_DIR")
	}
	var lab struct {
		Source, Index string
		Gens          []uint64
	}
	mustOK(t, json.Unmarshal(must2(os.ReadFile(dir+"/lab.json")), &lab))
	b := must2(os.ReadFile(os.Getenv("DF255_DATA") + ".query"))
	d := int(binary.LittleEndian.Uint32(b[4:]))
	ask := func(i int) json.RawMessage {
		v := make([]float32, d)
		for j := range v {
			v[j] = math.Float32frombits(binary.LittleEndian.Uint32(b[8+4*(i*d+j):]))
		}
		return must2(json.Marshal(v))
	}
	s := must2(OpenStore(dir + "/store"))
	defer s.Close()
	gen := lab.Gens[len(lab.Gens)-1]
	for _, x := range []struct {
		name string
		q    VectorQuery
		n    int
	}{{"exact", VectorQuery{Mode: "exact"}, 1}, {"approx e64", VectorQuery{Mode: "approx", Effort: 64}, 1}, {"auto", VectorQuery{}, 1}, {"auto x20", VectorQuery{}, 20},
		{"where 10%", VectorQuery{Where: &QueryExpr{Field: "tag", Op: "lt", Value: json.RawMessage("100")}}, 1}, {"where 10% exact", VectorQuery{Mode: "exact", Where: &QueryExpr{Field: "tag", Op: "lt", Value: json.RawMessage("100")}}, 1}} {
		var ms []float64
		var was, is runtime.MemStats
		for i := range 130 {
			q := x.q
			q.Version, q.From, q.Field, q.Metric, q.K, q.Select = 1, RecordsAt{ID: lab.Source, Generation: gen}, "v", VectorMetric(os.Getenv("DF255_METRIC")), 10, []string{"tag"}
			for j := range x.n {
				q.Vectors = append(q.Vectors, ask((i*x.n+j)%1000))
			}
			if i == 30 {
				runtime.ReadMemStats(&was)
			}
			began := time.Now()
			must2(s.VectorsQuery(t.Context(), &q))
			if i >= 30 {
				ms = append(ms, float64(time.Since(began).Microseconds())/1000)
			}
		}
		runtime.ReadMemStats(&is)
		slices.Sort(ms)
		fmt.Printf("%-16s p50 %7.2f p95 %7.2f ms, %6d KB allocated a request\n", x.name, ms[50], ms[95], (is.TotalAlloc-was.TotalAlloc)/100/1024)
	}
}
