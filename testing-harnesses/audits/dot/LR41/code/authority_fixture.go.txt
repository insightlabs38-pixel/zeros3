package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"sort"
	"testing"
	"time"
)

type ma65ApplyMetrics struct {
	a, b                                                  runtime.MemStats
	start                                                 time.Time
	ns                                                    int64
	calls0, bytes0, calls, sourceB                        int64
	changes, batches, scheduled, plannedReads, duplicates int
	plannedB, duplicateB                                  int64
	schedule                                              [32]byte
	deck                                                  []string
}

func ma65NativeObs() (*ma65ApplyMetrics, func()) {
	m := new(ma65ApplyMetrics)
	var seq []byte
	trace := os.Getenv("MA65_DECK") != ""
	profile := os.Getenv("MA65_PROFILE") == "1"
	ma65Observe = func(event byte, e *rgEval, ids []int32) {
		switch event {
		case 'A':
			if profile {
				pprof.SetGoroutineLabels(pprof.WithLabels(context.Background(), pprof.Labels("phase", "apply")))
			}
			m.calls0, m.bytes0 = authSrcStats()
			runtime.ReadMemStats(&m.a)
			m.start = time.Now()
		case 'C':
			m.changes = len(ids)
			if trace {
				for i, v := range ids {
					o := e.opt(v)
					n := gSizeMA65(e, v)
					if o.kind != rgDelta || o.win {
						continue
					}
					order := o.enc
					if order == nil {
						order = o.bases
					}
					row := fmt.Sprintf("C %d %d:%d", i, v, n)
					for _, u := range order {
						row += fmt.Sprintf(" %d:%d", u, gSizeMA65(e, u))
					}
					m.deck = append(m.deck, row)
				}
			}
		case 'P':
			m.batches++
			if trace {
				m.deck = append(m.deck, fmt.Sprint("P ", ids))
			}
			m.scheduled += len(ids)
			seq = binary.AppendUvarint(seq, uint64(len(ids)))
			seen := map[int32]bool{}
			read := func(u int32) {
				n := e.g.nodes[u].size
				m.plannedReads++
				m.plannedB += n
				if seen[u] {
					m.duplicates++
					m.duplicateB += n
				}
				seen[u] = true
			}
			for _, v := range ids {
				seq = binary.AppendUvarint(seq, uint64(v))
				read(v)
				o := e.opt(v)
				order := o.enc
				if order == nil {
					order = o.bases
				}
				for _, u := range order {
					read(u)
				}
			}
		case 'Z':
			m.ns = time.Since(m.start).Nanoseconds()
			runtime.ReadMemStats(&m.b)
			c, b := authSrcStats()
			m.calls, m.sourceB = c-m.calls0, b-m.bytes0
			m.schedule = sha256.Sum256(seq)
			if profile {
				pprof.SetGoroutineLabels(context.Background())
			}
		}
	}
	return m, func() { ma65Observe = nil }
}

func gSizeMA65(e *rgEval, v int32) int64 { return e.g.nodes[v].size }

func ma65ExactRecords(t *testing.T, l *authLab) (int, int64, [32]byte) {
	files, err := l.s.authFiles()
	mustOK(t, err)
	h := sha256.New()
	var n int
	var backed int64
	for _, f := range files {
		r, err := l.s.authLoad(f)
		mustOK(t, err)
		if r == nil {
			continue
		}
		b, err := r.marshal()
		mustOK(t, err)
		h.Write(binary.AppendUvarint(nil, uint64(len(b))))
		h.Write(b)
		n++
		backed += int64(len(b))
	}
	return n, backed, [32]byte(h.Sum(nil))
}

func TestMA65NativePublication(t *testing.T) {
	family, root := os.Getenv("MA65_FAMILY"), os.Getenv("MA65_FIXTURES")
	var l *authLab
	if family == "" || family == "df32" {
		family = "df32"
		l = df32Lab(t)
	} else if family == "fanout" {
		l = newAuthLab(t)
		base := b5Text(650652, 96<<10)
		l.put("basis", base)
		for i := range 64 {
			l.put(fmt.Sprintf("view/%02d", i), b5Mutate(base, uint64(426524+i), 5))
		}
		l.reclaim()
	} else {
		if root == "" {
			t.Skip("provide generated native fixture parent")
		}
		switch family {
		case "text-wide", "ladder-wide", "binary-wide":
		default:
			t.Fatal("unknown generated fixture")
		}
		l = &authLab{t: t, dir: t.TempDir()}
		mustOK(t, os.CopyFS(l.dir, os.DirFS(filepath.Join(root, family))))
		l.open()
		defer l.close()
	}
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	var live []manifestV1
	mustOK(t, l.s.eachLiveManifest(nil, func(x liveMan) error { live = append(live, x.man); return nil }))
	sort.Slice(live, func(i, j int) bool { return live[i].ObjectSHA256 < live[j].ObjectSHA256 })
	type sample struct {
		m           manifestV1
		whole, part []byte
		rng         byteRange
	}
	var samples []sample
	for i, m := range live {
		if len(live) > 32 && i%(len(live)/32) != 0 {
			continue
		}
		if m.TotalLength == 0 {
			continue
		}
		r := byteRange{m.TotalLength / 3, min(m.TotalLength-1, m.TotalLength/3+4095)}
		samples = append(samples, sample{m, repReadAll(t, l.s, m, byteRange{0, m.TotalLength - 1}), repReadAll(t, l.s, m, r), r})
	}
	if len(samples) == 0 {
		t.Fatal("no verification inputs")
	}
	if os.Getenv("MA65_EXHAUST_COLD") == "1" {
		runtime.GC()
	}
	m, off := ma65NativeObs()
	defer off()
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})
	p.Apply = true
	if family == "fanout" {
		p.MaxDepth, p.MaxBases = 1, 1
	}
	if os.Getenv("MA65_PREP_SMALL") == "1" {
		old := rgPrepBytes
		rgPrepBytes = 1
		defer func() { rgPrepBytes = old }()
	}
	if os.Getenv("MA65_RETAIN_CONTROL") == "1" {
		p.RetainDeltaPlans = true
	}
	var coldA, coldB runtime.MemStats
	runtime.ReadMemStats(&coldA)
	coldStart := time.Now()
	r, err := l.s.AuthorityOptimize(t.Context(), p)
	coldNS := time.Since(coldStart).Nanoseconds()
	runtime.ReadMemStats(&coldB)
	t.Logf("MA65COLD ns=%d bytes=%d allocs=%d encodes=%d", coldNS, coldB.TotalAlloc-coldA.TotalAlloc, coldB.Mallocs-coldA.Mallocs, r.Encodes)
	mustOK(t, err)
	off()
	if path := os.Getenv("MA65_DECK"); path != "" {
		f, err := os.Create(path)
		mustOK(t, err)
		for _, row := range m.deck {
			_, err := fmt.Fprintln(f, row)
			mustOK(t, err)
		}
		mustOK(t, f.Close())
	}
	if r.Failed != 0 || r.Applied == 0 || m.changes != len(r.Changes) || m.ns == 0 {
		t.Fatalf("no usable publication, applied=%d failed=%d observed=%d/%d", r.Applied, r.Failed, m.changes, len(r.Changes))
	}
	if runtime.GOMAXPROCS(0) == 1 && r.PreparedEncodes != 0 {
		t.Fatal("serial lane has prepared encodes")
	}
	if os.Getenv("MA65_REQUIRE_PR") == "1" && (r.PreparedEncodes == 0 || m.batches == 0) {
		t.Fatal("fixture never prepared")
	}
	d, err := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Applied, r.Bridges, r.Retired, r.Failed, r.Written, r.PreparedEncodes, r.Evals})
	mustOK(t, err)
	n, nb, rs := ma65ExactRecords(t, l)
	l.verifyOK("published")
	l.close()
	l.open()
	nr, nbr, rr := ma65ExactRecords(t, l)
	if n != nr || nb != nbr || rs != rr {
		t.Fatal("published record bytes changed on reopening")
	}
	l.verifyOK("reopened")
	for _, a := range samples {
		if !bytes.Equal(repReadAll(t, l.s, a.m, byteRange{0, a.m.TotalLength - 1}), a.whole) || !bytes.Equal(repReadAll(t, l.s, a.m, a.rng), a.part) {
			t.Fatalf("whole/range mismatch %s", a.m.ObjectSHA256)
		}
	}
	if len(l.want) > 0 {
		l.exact("reopened native generated")
	}
	compat, err := json.Marshal([]any{r.CDCOnly, r.Current, r.Local, r.Planned, r.Changes, r.Applied, r.Bridges, r.Retired, r.Failed, r.Written, r.Evals})
	mustOK(t, err)
	t.Logf("MA65RETAIN held=%d held_B=%d pruned=%t reused=%d prepared=%d normalized=%x", r.RetainedPlans, r.RetainedBytes, r.RetainedPruned, r.RetainedHits, r.PreparedEncodes, sha256.Sum256(compat))

	t.Logf("MA65NATIVE family=%s procs=%d ns=%d alloc_B=%d allocs=%d changes=%d applied=%d bridges=%d retired=%d written=%d prepared=%d batches=%d scheduled=%d potential_reads=%d potential_B=%d duplicate=%d duplicate_B=%d read_calls=%d read_B=%d records=%d record_B=%d samples=%d schedule=%x plan=%x rec=%x", family, runtime.GOMAXPROCS(0), m.ns, m.b.TotalAlloc-m.a.TotalAlloc, m.b.Mallocs-m.a.Mallocs, m.changes, r.Applied, r.Bridges, r.Retired, r.Written, r.PreparedEncodes, m.batches, m.scheduled, m.plannedReads, m.plannedB, m.duplicates, m.duplicateB, m.calls, m.sourceB, n, nb, len(samples), m.schedule, sha256.Sum256(d), rs)
}

func TestMA65ReportPartial(t *testing.T) {
	l := df32Lab(t)
	p := df24Policy(OptimizePolicy{Profile: "archive", Algorithm: "global", Discovery: "region"})
	p.Apply = true
	t.Setenv("ZEROS3_PLAN_CACHE", "off")
	count := 0
	old := testHook
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	defer func() { testHook = old }()
	testHook = func(point string) {
		if point != hookOptimizeBeforePublish {
			return
		}
		count++
		if count == 2 {
			cancel()
		}
	}
	r, err := l.s.AuthorityOptimize(ctx, p)
	testHook = old
	if !errors.Is(err, context.Canceled) || r.Applied != 1 || count != 2 {
		t.Fatalf("did not reach exactly one partial publication: applied=%d hook=%d err=%v", r.Applied, count, err)
	}
	msg, err := json.Marshal([]any{r.Changes, r.Applied, r.Written, r.Failed, r.Bridges, r.Retired})
	mustOK(t, err)
	l.close()
	l.open()
	l.verifyOK("partial publication")
	l.exact("partial publication reopened")
	n, nb, h := ma65ExactRecords(t, l)
	t.Logf("MA65PARTIAL applied=%d records=%d bytes=%d report=%x rec=%x", r.Applied, n, nb, sha256.Sum256(msg), h)
}
