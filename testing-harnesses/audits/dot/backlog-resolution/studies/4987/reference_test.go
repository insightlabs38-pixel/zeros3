package main

import (
	"bufio"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"testing"
)

// Test-only native pane composition over already verified/decoded state run
// entries, not a new wire format or stream client path. Aligned windows only.
func mergeStatePanes4987(entries map[string][]byte, start, width, pane int64, key string, maxPanes int) (stateWindow, error) {
	var out stateWindow
	if pane <= 0 || width <= 0 || width%pane != 0 || start%pane != 0 || start > math.MaxInt64-width || maxPanes < 0 || width/pane > int64(maxPanes) {
		return out, fmt.Errorf("sliding pane geometry or budget")
	}
	for at := start; at < start+width; at += pane {
		b := entries[string(stateWindowKey(at, []byte(key)))]
		if b == nil {
			continue
		}
		w, e := decodeStateWindow(b)
		if e != nil {
			return out, e
		}
		if w.count > math.MaxInt64-out.count || w.values > math.MaxInt64-out.values || w.late > math.MaxInt64-out.late {
			return out, fmt.Errorf("sliding pane count overflow")
		}
		out.merge(&w)
	}
	return out, nil
}
func TestStateSlidingNativePanes4987(t *testing.T) {
	const day = int64(86400 * 1000000)
	type source struct {
		Key, ID string
		T, V    int64
	}
	type delivery struct {
		r       source
		arrival int64
		tie     string
	}
	f, e := os.Open(os.Getenv("ZS_PYPI_EVENTS4987"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	sc := bufio.NewScanner(z)
	var ds []delivery
	for sc.Scan() {
		var r source
		if e = json.Unmarshal(sc.Bytes(), &r); e != nil {
			t.Fatal(e)
		}
		x, e := strconv.ParseUint(r.ID[:4], 16, 16)
		if e != nil {
			t.Fatal(e)
		}
		var delay int64
		if x < 4096 {
			delay = 35 * day
		} else if x < 12288 {
			delay = 7 * day
		}
		ds = append(ds, delivery{r, r.T + delay, r.ID})
		if x%19 == 0 {
			ds = append(ds, delivery{r, r.T + delay + 3*day, r.ID + "dup"})
		}
	}
	if e = sc.Err(); e != nil {
		t.Fatal(e)
	}
	sort.Slice(ds, func(i, j int) bool {
		if ds[i].arrival != ds[j].arrival {
			return ds[i].arrival < ds[j].arrival
		}
		return ds[i].tie < ds[j].tie
	})
	type expected struct{ count, late, sum, lo, hi int64 }
	type wk struct {
		key   string
		start int64
	}
	l1, l7 := day, 7*day
	for _, lateness := range []*int64{nil, &l1, &l7} {
		for _, g := range []struct{ width, step, pane int64 }{{28 * day, day, day}, {28 * day, 7 * day, 7 * day}, {30 * day, 7 * day, day}, {90 * day, day, day}} {
			sp := &StreamStateSpec{Kind: "window", Width: g.pane, Lateness: lateness}
			a := newStateApplier(sp, nil, 0)
			direct := map[wk]expected{}
			seen := map[string]bool{}
			var watermark *int64
			for i, d := range ds {
				r := d.r
				a.pending = append(a.pending, stateRecord{off: int64(i), time: r.T, key: []byte(r.Key), value: []byte(strconv.FormatInt(r.V, 10)), id: []byte(r.ID)})
				if (i+1)%512 == 0 || i == len(ds)-1 {
					if e := a.flush(); e != nil {
						t.Fatal(e)
					}
				}
				if seen[r.ID] {
					continue
				}
				seen[r.ID] = true
				late := lateness != nil && watermark != nil && r.T < *watermark-*lateness
				// Independent direct fanout; actual source times are positive epoch values.
				for st := r.T / g.step * g.step; st+g.width > r.T; st -= g.step {
					k := wk{r.Key, st}
					x := direct[k]
					if late {
						x.late++
					} else {
						if x.count == 0 {
							x.lo = r.V
							x.hi = r.V
						} else {
							x.lo = min(x.lo, r.V)
							x.hi = max(x.hi, r.V)
						}
						x.count++
						x.sum += r.V
					}
					direct[k] = x
				}
				if watermark == nil || r.T > *watermark {
					v := r.T
					watermark = &v
				}
			}
			if len(seen) != 21559 || a.counts.Duplicates != 1120 {
				t.Fatal("actual source membership", len(seen), a.counts)
			}
			entries := a.entries()
			keys := make([]wk, 0, len(direct))
			for k := range direct {
				keys = append(keys, k)
			}
			sort.Slice(keys, func(i, j int) bool {
				if keys[i].key != keys[j].key {
					return keys[i].key < keys[j].key
				}
				return keys[i].start < keys[j].start
			})
			for _, k := range keys {
				want := direct[k]
				got, e := mergeStatePanes4987(entries, k.start, g.width, g.pane, k.key, 128)
				if e != nil {
					t.Fatal(e)
				}
				if got.count != want.count || got.values != want.count || got.late != want.late {
					t.Fatalf("counts %v %+v %+v", k, want, got)
				}
				if want.count > 0 {
					if got.sum.String() != strconv.FormatInt(want.sum, 10) || got.min.String() != strconv.FormatInt(want.lo, 10) || got.max.String() != strconv.FormatInt(want.hi, 10) {
						t.Fatalf("decimal aggregate %v %+v %s/%s/%s", k, want, got.sum.String(), got.min.String(), got.max.String())
					}
				}
			}
			name := "nil"
			if lateness != nil {
				name = fmt.Sprint(*lateness / day)
			}
			t.Logf("lateness_days=%s width_days=%d step_days=%d native_decoded_panes=%d verified_windows=%d duplicates=%d late=%d exact=true", name, g.width/day, g.step/day, len(entries)-len(a.ids), len(keys), a.counts.Duplicates, a.counts.Late)
			if _, e := mergeStatePanes4987(entries, 1, g.width, g.pane, "x", 128); e == nil {
				t.Fatal("unaligned accepted")
			}
			if _, e := mergeStatePanes4987(entries, 0, g.width, g.pane, "x", 1); e == nil {
				t.Fatal("pane budget accepted")
			}
		}
	}
}
