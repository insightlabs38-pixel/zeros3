//go:build df225lab

package main

// DF225 lab: a state's builds and queries against a full replay of the stream and against the stream's own index.
// go test -tags df225lab -run TestDF225Lab -timeout 2h . with DF225_OUT (a directory) and DF225_EVENTS (JSON lines of
// git_events.py); the synthetic workload is made here. Not a regression test.

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"syscall"
	"testing"
	"time"
)

type df225Meter struct {
	wall, cpu time.Duration
	alloc     uint64
	t0        time.Time
	c0        time.Duration
	a0        uint64
}

func df225CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func (m *df225Meter) start() {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	m.t0, m.c0, m.a0 = time.Now(), df225CPU(), ms.TotalAlloc
}

func (m *df225Meter) stop() {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	m.wall, m.cpu, m.alloc = time.Since(m.t0), df225CPU()-m.c0, ms.TotalAlloc-m.a0
}

// df225Synthetic: records of 100 000 keys by a Zipf law, 20 groups, 5% late by up to a minute, 3% sent again.
func df225Synthetic(n int) []byte {
	rnd := rand.New(rand.NewPCG(2251, 7))
	z := rand.NewZipf(rnd, 1.1, 2, 99_999)
	var b bytes.Buffer
	at := int64(1_767_225_600_000_000)
	var sent []string
	for i := range n {
		at += int64(rnd.IntN(7200))
		if rnd.IntN(33) == 0 && len(sent) > 0 {
			b.WriteString(sent[rnd.IntN(len(sent))])
			continue
		}
		t := at
		if rnd.IntN(20) == 0 {
			t -= int64(rnd.IntN(60_000_000))
		}
		k := z.Uint64()
		line := fmt.Sprintf(`{"t":%d,"k":"key%06d","dir":"g%02d","v":"%d.%02d","id":"r%d"}`+"\n", t, k, k%20, rnd.IntN(5000), rnd.IntN(100), i)
		if len(sent) < 4096 {
			sent = append(sent, line)
		} else {
			sent[rnd.IntN(len(sent))] = line
		}
		b.WriteString(line)
	}
	return b.Bytes()
}

func df225Slices(data []byte, n int) [][]byte {
	var out [][]byte
	for i := range n {
		end := len(data) * (i + 1) / n
		if i < n-1 {
			end += bytes.IndexByte(data[end:], '\n') + 1
		}
		start := 0
		if len(out) > 0 {
			start = int(len(bytes.Join(out, nil)))
		}
		out = append(out, data[start:end])
	}
	return out
}

func TestDF225Lab(t *testing.T) {
	outDir := os.Getenv("DF225_OUT")
	if outDir == "" {
		t.Skip("DF225_OUT")
	}
	var log bytes.Buffer
	emit := func(v map[string]any) {
		log.Write(streamLine(v))
		t.Logf("%s", streamLine(v))
	}
	defer func() { os.WriteFile(filepath.Join(outDir, "lab.jsonl"), log.Bytes(), 0o644) }()
	workloads := []struct {
		name  string
		data  []byte
		width int64
		span  int64 // of a window query
	}{}
	if p := os.Getenv("DF225_EVENTS"); p != "" {
		b, err := os.ReadFile(p)
		mustOK(t, err)
		workloads = append(workloads, struct {
			name        string
			data        []byte
			width, span int64
		}{"git", b, 3600_000_000, 7 * 24 * 3600_000_000})
	}
	workloads = append(workloads, struct {
		name        string
		data        []byte
		width, span int64
	}{"synthetic", df225Synthetic(cmp.Or(df225Env("DF225_SYNTH"), 1_000_000)), 60_000_000, 600_000_000})
	ctx := context.Background()
	if n := df225Env("DF225_BLOCK"); n > 0 {
		stateBlockBytes = n
	}
	for _, wl := range workloads {
		mustOK(t, os.WriteFile(filepath.Join(outDir, wl.name+".source"), wl.data, 0o644))
		l := df225Lab(t, t.TempDir())
		cfg := StreamAppendConfig{Rule: streamRule{Time: "t", Series: "k", TimeFormat: "unix_us"}, Segment: 8 << 20, Block: 64 << 10, Batch: 256 << 10, At: -1}
		specs := map[string]StreamStateSpec{
			"latest": {Kind: "latest", Key: "k", Value: "v", ID: "id", Order: "time"},
			"window": {Kind: "window", Key: "dir", Value: "v", ID: "id", Width: wl.width},
		}
		names := slices.Sorted(func(yield func(string) bool) {
			for k := range specs {
				if !yield(k) {
					return
				}
			}
		})
		var written = map[string]int64{}
		var buildWall = map[string]time.Duration{}
		for i, part := range df225Slices(wl.data, 10) {
			l.add("s", part, cfg)
			for _, name := range names {
				sp := specs[name]
				c := df225RawState(l, "s", name)
				var m df225Meter
				m.start()
				g, err := c.build(ctx, StreamStateBuild{Spec: &sp})
				m.stop()
				mustOK(t, err)
				written[name] += c.stats.Written
				buildWall[name] += m.wall
				emit(map[string]any{"wl": wl.name, "arm": "build", "state": name, "step": i, "suffix": len(part), "wall_ms": m.wall.Seconds() * 1e3,
					"cpu_ms": m.cpu.Seconds() * 1e3, "alloc_mb": float64(m.alloc) / 1e6, "read": c.stats.SourceBytes + c.stats.StateBytes,
					"written": c.stats.Written, "runs": g.Runs, "state_bytes": g.Bytes, "merged": c.stats.RunsMerged, "id_lookups": c.stats.IDLookups})
			}
		}
		for _, name := range names { // one build of the whole prefix, as a rebuild from the stream
			sp := specs[name]
			c := df225RawState(l, "s", name+"-full")
			var m df225Meter
			m.start()
			g, err := c.build(ctx, StreamStateBuild{Spec: &sp})
			m.stop()
			mustOK(t, err)
			st, err := df225RawState(l, "s", name).status(ctx)
			mustOK(t, err)
			last := st[len(st)-1]
			emit(map[string]any{"wl": wl.name, "arm": "rebuild", "state": name, "wall_ms": m.wall.Seconds() * 1e3, "cpu_ms": m.cpu.Seconds() * 1e3,
				"alloc_mb": float64(m.alloc) / 1e6, "read": c.stats.SourceBytes, "written": c.stats.Written, "state_bytes": g.Bytes,
				"incremental_state_bytes": last.Bytes, "incremental_runs": last.Runs, "incremental_written": written[name],
				"incremental_wall_ms": buildWall[name].Seconds() * 1e3, "stream_bytes": len(wl.data), "counts": last.Counts})
			// Dumps for the independent check.
			es, _, _, err := df225RawState(l, "s", name).query(ctx, StateQuery{Deleted: true})
			mustOK(t, err)
			var dump bytes.Buffer
			for _, e := range es {
				dump.Write(streamLine(e))
			}
			mustOK(t, os.WriteFile(filepath.Join(outDir, wl.name+"-"+name+".jsonl"), dump.Bytes(), 0o644))
			v, err := df225RawState(l, "s", name).verify(ctx, 0)
			if err != nil || !v.Rebuilt {
				t.Fatalf("%s %s: verify %+v %v", wl.name, name, v, err)
			}
		}

		// Queries: 5 rounds, arms rotated. Keys and windows drawn once.
		rnd := rand.New(rand.NewPCG(225, uint64(len(wl.data))))
		all, _, _, err := df225RawState(l, "s", "latest").query(ctx, StateQuery{})
		mustOK(t, err)
		var keys []string
		for range 50 {
			keys = append(keys, all[rnd.IntN(len(all))].Key)
		}
		slices.Sort(keys)
		keys = slices.Compact(keys)
		wins, _, _, err := df225RawState(l, "s", "window").query(ctx, StateQuery{})
		mustOK(t, err)
		from := *wins[rnd.IntN(len(wins))].Window
		to := from + wl.span
		reduce := func(sp StreamStateSpec, data []byte, base int64, keep func(StateEntry) bool) []StateEntry {
			scat, err := l.client("s").catalog(ctx)
			mustOK(t, err)
			a := newStateApplier(&sp, scat.parser, base)
			a.hash = newStateHash()
			a.Write(data)
			mustOK(t, a.flush())
			delta := a.entries()
			var out []StateEntry
			ks := make([]string, 0, len(delta))
			for k := range delta {
				ks = append(ks, k)
			}
			sort.Strings(ks)
			q := StateQuery{}
			for _, k := range ks {
				if !stateSelected(&sp, &q, []byte(k)) {
					continue
				}
				e, err := stateEntryOf(&sp, []byte(k), delta[k])
				mustOK(t, err)
				if keep(e) && !e.Deleted {
					out = append(out, e)
				}
			}
			return out
		}
		type arm struct {
			name string
			run  func() ([]StateEntry, int64)
		}
		inKeys := func(e StateEntry) bool { return slices.Contains(keys, e.Key) }
		inSpan := func(e StateEntry) bool { return *e.Window >= from && *e.Window < to }
		queries := map[string][]arm{
			"keys": {
				{"state", func() ([]StateEntry, int64) {
					c := df225RawState(l, "s", "latest")
					es, _, _, err := c.query(ctx, StateQuery{Keys: keys})
					mustOK(t, err)
					return es, c.stats.StateBytes
				}},
				{"index", func() ([]StateEntry, int64) { // the stream's selection by series, reduced; every record of a key's ids is in it
					var b bytes.Buffer
					c := l.client("s")
					c.wire = "raw"
					mustOK(t, c.read(ctx, &b, StreamQuery{Series: keys}))
					return df225Offsetless(reduce(specs["latest"], b.Bytes(), 0, inKeys)), c.stats.DataBytes + c.stats.IndexBytes + c.stats.CatalogBytes
				}},
				{"replay", func() ([]StateEntry, int64) {
					var b bytes.Buffer
					c := l.client("s")
					c.wire = "raw"
					mustOK(t, c.read(ctx, &b, StreamQuery{}))
					return reduce(specs["latest"], b.Bytes(), 0, inKeys), c.stats.DataBytes + c.stats.IndexBytes + c.stats.CatalogBytes
				}},
			},
			"windows": {
				{"state", func() ([]StateEntry, int64) {
					c := df225RawState(l, "s", "window")
					es, _, _, err := c.query(ctx, StateQuery{From: &from, To: &to})
					mustOK(t, err)
					return es, c.stats.StateBytes
				}},
				{"index", func() ([]StateEntry, int64) { // the stream's selection by time: membership of a window is by time alone
					var b bytes.Buffer
					c := l.client("s")
					c.wire = "raw"
					mustOK(t, c.read(ctx, &b, StreamQuery{From: &from, To: &to}))
					return reduce(specs["window"], b.Bytes(), 0, inSpan), c.stats.DataBytes + c.stats.IndexBytes + c.stats.CatalogBytes
				}},
				{"replay", func() ([]StateEntry, int64) {
					var b bytes.Buffer
					c := l.client("s")
					c.wire = "raw"
					mustOK(t, c.read(ctx, &b, StreamQuery{}))
					return reduce(specs["window"], b.Bytes(), 0, inSpan), c.stats.DataBytes + c.stats.IndexBytes + c.stats.CatalogBytes
				}},
			},
		}
		for _, qn := range []string{"keys", "windows"} {
			arms := queries[qn]
			var want []byte
			for round := range 5 {
				for j := range arms {
					a := arms[(j+round)%len(arms)]
					var m df225Meter
					m.start()
					got, read := a.run()
					m.stop()
					cmpTo := got
					if qn == "keys" {
						cmpTo = df225Offsetless(got)
					} else if a.name != "state" {
						// A window whose records are all duplicates of records outside the selection would differ: none here, checked.
					}
					if b := streamLine(cmpTo); want == nil {
						want = b
					} else if !bytes.Equal(b, want) {
						t.Fatalf("%s %s %s: the answer differs (%d entries)", wl.name, qn, a.name, len(got))
					}
					emit(map[string]any{"wl": wl.name, "arm": a.name, "query": qn, "round": round, "wall_ms": m.wall.Seconds() * 1e3,
						"cpu_ms": m.cpu.Seconds() * 1e3, "alloc_mb": float64(m.alloc) / 1e6, "read": read, "entries": len(got), "keys": len(keys)})
				}
			}
		}
		raw, _ := json.Marshal(keys)
		os.WriteFile(filepath.Join(outDir, wl.name+"-keys.json"), raw, 0o644)
		os.WriteFile(filepath.Join(outDir, wl.name+"-span.json"), []byte(fmt.Sprintf(`{"from":%d,"to":%d}`, from, to)), 0o644)
		l.ts.Close()
	}
}

// df225Offsetless compares latest values without the offset that names the record: a selection reduced alone
// cannot know it, the time and value it can.
func df225Offsetless(es []StateEntry) []StateEntry {
	out := slices.Clone(es)
	for i := range out {
		out[i].Offset = nil
	}
	return out
}

func df225Env(k string) int {
	n, _ := strconv.Atoi(os.Getenv(k))
	return n
}

func df225RawState(l *df177Lab, stream, name string) *streamStateClient {
	c := df225State(l, stream, name)
	c.s.wire = "raw" // loopback: the same wire for every arm
	return c
}
