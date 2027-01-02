//go:build df265lab

package main

// Lab of section 16zz27 (DF265): one query by joins of two (force 1), by joins of many (2) and as the plan chooses (0), in turns, in one process.
import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestDF265Lab(t *testing.T) {
	dir := os.Getenv("MW_STORE")
	if dir == "" {
		t.Skip("MW_STORE is not set")
	}
	s, err := OpenStoreShared(dir)
	mustOK(t, err)
	defer s.Close()
	from := map[string]SQLFrom{}
	for _, f := range strings.Fields(os.Getenv("MW_FROM")) {
		n, id, _ := strings.Cut(f, "=")
		x := SQLFrom{}
		if strings.HasPrefix(id, "{") {
			x.Graph = &SQLGraph{}
			mustOK(t, json.Unmarshal([]byte(id), x.Graph))
		} else if at, gen, ok := strings.Cut(id, "@"); ok {
			x.Records = at
			x.Generation, _ = strconv.ParseUint(gen, 10, 64)
		} else {
			x.Records = id
		}
		from[n] = x
	}
	n, _ := strconv.Atoi(os.Getenv("MW_N"))
	for _, v := range strings.Fields(os.Getenv("MW_ORDER")) { // an order of variables, from 1
		k, _ := strconv.Atoi(v)
		mwOrder = append(mwOrder, k-1)
	}
	memory, _ := strconv.ParseInt(os.Getenv("MW_MEMORY"), 10, 64)
	raw, err := os.ReadFile(os.Getenv("MW_QUERIES"))
	mustOK(t, err)
	for _, q := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		name, text, _ := strings.Cut(q, "\t")
		took := map[int][]float64{}
		first := map[int][]float64{}
		ends, heaps, rows := map[int]string{}, map[int]uint64{}, map[int]int{}
		forces := []int{}
		for _, f := range strings.Fields(os.Getenv("MW_FORCE")) {
			k, _ := strconv.Atoi(f)
			forces = append(forces, k)
		}
		for i := range n {
			for k := range forces {
				f := forces[k]
				if i%2 == 1 {
					f = forces[len(forces)-1-k]
				}
				mwForce = f % 10
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				var one time.Duration
				n := 0
				end, err := s.SQL(t.Context(), &SQLRequest{Version: 1, SQL: text, From: from, Memory: memory}, func(*SQLHead) error { return nil }, func([]byte) error {
					if n++; n == 1 {
						one = time.Since(at)
					}
					return nil
				})
				if err != nil {
					t.Fatalf("%s: %v", text, err)
				}
				took[f], first[f] = append(took[f], time.Since(at).Seconds()*1e3), append(first[f], one.Seconds()*1e3)
				runtime.ReadMemStats(&b)
				ends[f], heaps[f], rows[f] = string(end.Stats), b.TotalAlloc-a.TotalAlloc, n
			}
		}
		for _, f := range forces {
			var st sqlStats
			mustOK(t, json.Unmarshal([]byte(ends[f]), &st))
			mid, read, how := int64(0), int64(0), ""
			var walk func(x *BagStats, top bool)
			walk = func(x *BagStats, top bool) {
				if x.Op == "join" || strings.HasPrefix(x.Op, "join") {
					mid += x.Rows
				}
				if read += x.Read; x.Op == "meet" {
					how = x.How
				}
				for _, y := range x.Inputs {
					walk(y, false)
				}
			}
			walk(st.Plan, true)
			for _, y := range st.Scans {
				if y.RelStats != nil {
					read += y.Rows
				}
			}
			slices.Sort(took[f])
			slices.Sort(first[f])
			fmt.Printf("%-28s force %d  ms %8.1f (%.1f to %.1f) first row %8.1f  rows %d  of joins %d  read %d  peak %.1f MB  spilled %d MB  allocated %d MB  %s\n", name, f, took[f][len(took[f])/2], took[f][0], took[f][len(took[f])-1], first[f][len(first[f])/2], rows[f], mid, read,
				float64(st.Peak)/1e6, st.Spilled>>20, heaps[f]>>20, how)
		}
	}
}

// With MW_FORCED the labs of other sections (TestDF259Queries) run with many inputs joined at once wherever that can be done.
func init() {
	if k, err := strconv.Atoi(os.Getenv("MW_FORCED")); err == nil {
		mwForce = k
	}
}
