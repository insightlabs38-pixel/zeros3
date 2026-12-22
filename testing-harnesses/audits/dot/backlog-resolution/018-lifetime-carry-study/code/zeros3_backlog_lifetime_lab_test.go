//go:build df85lab

package main

// DF85 physical-lifecycle lab (research harness, never part of the ordinary suite). Copy into an engine
// tree as zeros3_df85lab_test.go and build with -tags df85lab (code/lab.sh does both).
//
// DF85_MANIFEST: F29/F25 fetcher manifest rows (key, version_index, version, sha256, size, path), or
// "synth:<kind>:<n>" for generated inputs (rand: incompressible, text: compressible small objects), or
// "synth:zipf:<keys>:<versions>" (text versions of Zipf(1.1)-chosen keys: skewed overwrite lifetimes).
// DF85_SCRIPT: comma-separated steps executed in order:
//   put           every manifest row as the next version of its key (unchanged bytes skipped)
//   putN:<k>      the next k versions round-robin over keys (low-ingest slices)
//   pass          one scheduled online pass (defaultMaintOptions, reuse) ; passN:<k> k passes
//   conv          scheduled passes until two in a row change nothing (at most 12)
//   reopen        Close and open again (timed)
//   prune:<k>     keep the newest k historical versions of every key
//   del:<k>       delete every k-th key (sorted) and prune its history
//   snap          publish a snapshot of the bucket (a retained root)
//   dropsnap      delete the oldest snapshot
//   clock:<dur>   advance the lab clock (df85Clock; the engine reads it only if the candidate uses it)
//   offline       Close, offline repack -apply (sealing every segment, default options), reopen
//   dissect       print the physical attribution (DF85PHYS)
//   loop:N:a;b    run steps a, b, ... N times
// Every step prints DF85STEP with CPU, wall, write_bytes and the pack/segment counts; byte-time is
// integrated over the step index (one unit per step) and over the lab clock. After the script every
// live version is read back exactly and verify -deep must pass (DF85CHECK).

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func df85CPU() time.Duration {
	var ru syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

func df85IO() (wchar, wbytes int64) {
	b, err := os.ReadFile("/proc/self/io")
	if err != nil {
		return
	}
	for _, l := range strings.Split(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			continue
		}
		v, _ := strconv.ParseInt(f[1], 10, 64)
		switch f[0] {
		case "wchar:":
			wchar = v
		case "write_bytes:":
			wbytes = v
		}
	}
	return
}

type df85Row struct {
	key, path string
	vi        int
	body      []byte
}

func df85Rows(t *testing.T, spec string) []df85Row {
	if k, ok := strings.CutPrefix(spec, "synth:"); ok {
		f := strings.Split(k, ":")
		n, _ := strconv.Atoi(f[1])
		r := rand.New(rand.NewSource(85))
		var rows []df85Row
		words := []string{"alpha", "beta", "gamma", "delta", "func", "return", "if", "else", "for", "range", "{", "}", "(", ")", "\n\t"}
		if f[0] == "zipf" { // zipf:<keys>:<versions>: text versions, keys drawn Zipf(1.1): hot keys overwritten often
			v, _ := strconv.Atoi(f[2])
			z := rand.NewZipf(r, 1.1, 1, uint64(n-1))
			perm := r.Perm(n) // hot keys spread over the key space
			seen := map[string]int{}
			for i := 0; i < v; i++ {
				key := fmt.Sprintf("z%05d", perm[z.Uint64()])
				size := 512 + r.Intn(12<<10)
				b := make([]byte, 0, size+16)
				for len(b) < size {
					b = append(b, words[r.Intn(len(words))]...)
					b = append(b, ' ')
					if r.Intn(6) == 0 {
						b = strconv.AppendInt(b, int64(r.Intn(1e6)), 10)
					}
				}
				rows = append(rows, df85Row{key: key, vi: seen[key], body: b})
				seen[key]++
			}
			return rows
		}
		for i := 0; i < n; i++ {
			size := 512 + r.Intn(12<<10)
			b := make([]byte, 0, size)
			switch f[0] {
			case "rand":
				b = b[:size]
				r.Read(b)
			case "text":
				for len(b) < size {
					b = append(b, words[r.Intn(len(words))]...)
					b = append(b, ' ')
				}
			}
			rows = append(rows, df85Row{key: fmt.Sprintf("k%05d", i%(n/3+1)), vi: i / (n/3 + 1), body: b})
		}
		return rows
	}
	raw, err := os.ReadFile(spec)
	mustOK(t, err)
	var rows []df85Row
	for _, l := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		f := strings.Split(l, "\t")
		vi, _ := strconv.Atoi(f[1])
		rows = append(rows, df85Row{key: f[0], path: f[5], vi: vi})
	}
	slices.SortStableFunc(rows, func(a, b df85Row) int { return a.vi - b.vi })
	return rows
}

type df85Lab struct {
	t       *testing.T
	dir     string
	s       *Store
	rows    []df85Row
	next    int
	hist    map[string][][]byte
	snaps   []string
	step    int
	clock   time.Duration
	byteT   float64 // sum over steps of physical bytes (byte-steps)
	byteC   float64 // integral of physical bytes over the lab clock (byte-hours)
	lastPhy int64
	written int64 // write_bytes total (device)
	opt     MaintOptions
}

func (l *df85Lab) body(r df85Row) []byte {
	if r.body != nil {
		return r.body
	}
	b, err := os.ReadFile(r.path)
	mustOK(l.t, err)
	return b
}

func (l *df85Lab) putRow(r df85Row) {
	b := l.body(r)
	if h := l.hist[r.key]; len(h) > 0 && bytes.Equal(h[len(h)-1], b) {
		return
	}
	l.hist[r.key] = append(l.hist[r.key], b)
	_, err := l.s.PutObject("b", r.key, b, "application/octet-stream", nil)
	mustOK(l.t, err)
}

// physical walks the store: apparent and allocated bytes by top-level area.
func (l *df85Lab) physical() (app, alloc int64, by map[string][2]int64, packs, segs int) {
	by = map[string][2]int64{}
	filepath.WalkDir(l.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		var st syscall.Stat_t
		if syscall.Stat(p, &st) != nil {
			return nil
		}
		rel, _ := filepath.Rel(l.dir, p)
		top := strings.SplitN(rel, string(filepath.Separator), 2)[0]
		if strings.HasSuffix(p, ".pack") {
			packs++
			top = "packs"
		}
		if strings.HasSuffix(p, ".seg") || strings.HasSuffix(p, ".sg2") {
			segs++
		}
		v := by[top]
		v[0] += st.Size
		v[1] += st.Blocks * 512
		by[top] = v
		app += st.Size
		alloc += st.Blocks * 512
		return nil
	})
	return
}

// dissect attributes pack and segment records: live payload, dead payload, unit records, framing.
func (l *df85Lab) dissect(tag string) {
	t := l.t
	rr, err := l.s.reachabilityScanOpts(reachOpts{})
	mustOK(t, err)
	live := rr.liveSet()
	seen := map[[32]byte]bool{}
	type acc struct{ files, live, dead, units, frame, fixed, liveRec, deadRec, coded int64 }
	var pk, sg acc
	walk := func(path string, a *acc, sealed bool) {
		var es []packEntry
		var size int64
		if sealed {
			info, e, err := loadPackFile(path)
			if err != nil {
				return
			}
			es, size = e, info.size
		} else {
			sc, err := scanSegmentFile(path)
			if err != nil {
				return
			}
			es, size = sc.entries, sc.valid
		}
		a.files++
		var rec int64
		f, _ := os.Open(path)
		defer f.Close()
		for _, e := range es {
			rec += int64(e.stored)
			a.frame += e.recHdr() + packIndexEntrySize
			if e.codec != packCodecRaw {
				a.coded += int64(e.stored)
			}
			unit := false
			if e.codec == packCodecRaw && e.stored >= 4 {
				var m [4]byte
				if _, err := f.ReadAt(m[:], int64(e.off)); err == nil && string(m[:]) == txnMagic {
					unit = true
				}
			}
			switch {
			case unit:
				a.units += int64(e.stored)
			case live.has(e.sha) && !seen[e.sha]:
				seen[e.sha] = true
				a.live += int64(e.stored)
				a.liveRec++
			default:
				a.dead += int64(e.stored)
				a.deadRec++
			}
		}
		a.fixed += size - rec
	}
	filepath.WalkDir(l.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		switch {
		case strings.HasSuffix(p, ".pack"):
			walk(p, &pk, true)
		case strings.HasSuffix(p, ".seg") || strings.HasSuffix(p, ".sg2"):
			walk(p, &sg, false)
		}
		return nil
	})
	app, alloc, by, _, _ := l.physical()
	areas, _ := json.Marshal(by)
	fmt.Printf("DF85PHYS\t%s\tstep=%d\tapp=%d\talloc=%d\tpacks=%d\tpk_live=%d\tpk_dead=%d\tpk_units=%d\tpk_frame=%d\tpk_coded=%d\tpk_liverec=%d\tpk_deadrec=%d\tsegs=%d\tsg_live=%d\tsg_dead=%d\tsg_units=%d\tsg_frame=%d\tareas=%s\n",
		tag, l.step, app, alloc, pk.files, pk.live, pk.dead, pk.units, pk.frame+pk.fixed, pk.coded, pk.liveRec, pk.deadRec, sg.files, sg.live, sg.dead, sg.units, sg.frame+sg.fixed, areas)
}

func (l *df85Lab) pass() MaintReport {
	opt := l.opt
	opt.reuse = true
	df85PrePass(l)
	rep, err := l.s.maintainOnline(l.t.Context(), opt)
	mustOK(l.t, err)
	j, _ := json.Marshal(struct {
		W, C, R, Rot, Rec, Cand, Def int64
		Graph                        string
	}{int64(rep.PacksWritten), rep.BytesWritten, rep.BytesReclaimed, rep.RotatedBytes, int64(rep.RecordsCopied), int64(rep.CandidatePacks), int64(rep.PacksDeferred), rep.GraphMark})
	due := df85Due(&rep)
	fmt.Printf("DF85PASS\t%d\t%s\tidle=%v%s\n", l.step, j, rep.foundNothing(), due)
	return rep
}

// age moves the modification times of the store's segment and pack files back
// by d (each inode once: a sealed segment's pack is a hard link): what the
// engine can see of d passing (only file times, never a lab clock in the engine).
func (l *df85Lab) age(d time.Duration) {
	seen := map[uint64]bool{}
	for _, sub := range []string{"segments", "packs", "tiers"} {
		filepath.WalkDir(filepath.Join(l.dir, sub), func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			fi, err := os.Stat(p)
			if err != nil {
				return nil
			}
			if st, ok := fi.Sys().(*syscall.Stat_t); ok {
				if seen[st.Ino] {
					return nil
				}
				seen[st.Ino] = true
			}
			mustOK(l.t, os.Chtimes(p, fi.ModTime().Add(-d), fi.ModTime().Add(-d)))
			return nil
		})
	}
}

func (l *df85Lab) reopen() time.Duration {
	mustOK(l.t, l.s.Close())
	t0 := time.Now()
	s, err := openStoreWith(l.dir, true, true, true)
	mustOK(l.t, err)
	l.s = s
	return time.Since(t0)
}

func (l *df85Lab) run(step string) {
	t := l.t
	name, arg, _ := strings.Cut(step, ":")
	c0, w0 := df85CPU(), time.Now()
	_, wb0 := df85IO()
	extra := ""
	switch name {
	case "put":
		for ; l.next < len(l.rows); l.next++ {
			l.putRow(l.rows[l.next])
		}
	case "putN":
		k, _ := strconv.Atoi(arg)
		for i := 0; i < k && l.next < len(l.rows); i++ {
			l.putRow(l.rows[l.next])
			l.next++
		}
	case "pass":
		l.pass()
	case "passN":
		k, _ := strconv.Atoi(arg)
		for range k {
			l.pass()
		}
	case "conv":
		n, quiet := 0, 0
		for ; n < 12 && quiet < 2; n++ {
			if rep := l.pass(); rep.foundNothing() && rep.RotatedBytes == 0 {
				quiet++
			} else {
				quiet = 0
			}
		}
		extra = fmt.Sprintf("\tpasses=%d", n)
	case "reopen":
		extra = fmt.Sprintf("\topen_ms=%.2f", float64(l.reopen().Microseconds())/1000)
	case "prune":
		k, _ := strconv.Atoi(arg)
		res, err := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", KeepLast: &k})
		mustOK(t, err)
		mustOK(t, l.s.ApplyHistoryPrune(&res))
		for key, h := range l.hist {
			if len(h) > k+1 {
				l.hist[key] = h[len(h)-k-1:]
			}
		}
	case "del":
		every, _ := strconv.Atoi(arg)
		keys := slices.Sorted(func(yield func(string) bool) {
			for k := range l.hist {
				if !yield(k) {
					return
				}
			}
		})
		for i, key := range keys {
			if i%every != every-1 {
				continue
			}
			mustOK(t, l.s.DeleteObject("b", key))
			zero := 0
			res, err := l.s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Key: key, KeepLast: &zero})
			mustOK(t, err)
			mustOK(t, l.s.ApplyHistoryPrune(&res))
			delete(l.hist, key)
		}
	case "snap":
		entries, err := l.s.captureSnapshotEntries("b", "")
		mustOK(t, err)
		id := newUUIDv7()
		mustOK(t, l.s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: id,
			CreatedAt: time.Now().UTC(), SourceBucket: "b", Entries: entries}))
		l.snaps = append(l.snaps, id)
	case "dropsnap":
		if len(l.snaps) > 0 {
			mustOK(t, l.s.deleteSnapshot(l.snaps[0]))
			l.snaps = l.snaps[1:]
		}
	case "clock":
		d, err := time.ParseDuration(arg)
		mustOK(t, err)
		l.byteC += float64(l.lastPhy) * d.Hours()
		l.clock += d
		l.age(d)
		df85Advance(d)
	case "offline":
		mustOK(t, l.s.Close())
		_, err := runRepackDefault(l.dir)
		mustOK(t, err)
		s, err := openStoreWith(l.dir, true, true, true)
		mustOK(t, err)
		l.s = s
	case "dissect":
		l.dissect(arg)
	case "reads": // reads:N whole GETs of random current keys, warm, fixed seed
		k, _ := strconv.Atoi(arg)
		keys := slices.Sorted(func(yield func(string) bool) {
			for key := range l.hist {
				if !yield(key) {
					return
				}
			}
		})
		r := rand.New(rand.NewSource(85))
		lat := make([]float64, 0, k)
		for range k {
			key := keys[r.Intn(len(keys))]
			t0 := time.Now()
			_, got, err := l.s.GetObject("b", key)
			mustOK(t, err)
			lat = append(lat, float64(time.Since(t0).Nanoseconds())/1000)
			if h := l.hist[key]; !bytes.Equal(got, h[len(h)-1]) {
				t.Fatalf("%s: differs", key)
			}
		}
		slices.Sort(lat)
		q := func(p float64) float64 { return lat[min(len(lat)-1, int(p*float64(len(lat))))] }
		extra = fmt.Sprintf("	get_p50_us=%.1f	get_p99_us=%.1f", q(0.5), q(0.99))
	case "loop": // loop:N:step;step;... (inner steps print their own DF85STEP lines)
		n, body, _ := strings.Cut(arg, ":")
		k, _ := strconv.Atoi(n)
		for range k {
			for _, st := range strings.Split(body, ";") {
				l.run(st)
			}
		}
		return
	default:
		t.Fatalf("unknown step %q", step)
	}
	_, wb := df85IO()
	l.written += wb - wb0
	app, alloc, _, packs, segs := l.physical()
	l.lastPhy = alloc
	l.byteT += float64(alloc)
	fmt.Printf("DF85STEP\t%d\t%s\tcpu=%.4f\twall=%.4f\twrite_bytes=%d\tapp=%d\talloc=%d\tpacks=%d\tsegs=%d%s\n", l.step, step,
		(df85CPU() - c0).Seconds(), time.Since(w0).Seconds(), wb-wb0, app, alloc, packs, segs, extra)
	l.step++
}

func TestDF85Lab(t *testing.T) {
	spec := os.Getenv("DF85_MANIFEST")
	if spec == "" {
		t.Skip("set DF85_MANIFEST")
	}
	dir := t.TempDir()

	s, err := openStoreWith(dir, true, true, true)
	mustOK(t, err)
	mustOK(t, s.CreateBucket("b"))
	l := &df85Lab{t: t, dir: dir, s: s, rows: df85Rows(t, spec), hist: map[string][][]byte{}, opt: defaultMaintOptions()}
	if v, err := strconv.Atoi(os.Getenv("DF85_SEALMIN_KIB")); err == nil && v > 0 {
		segMinSealBytes = int64(v) << 10 // lab floor (F29 H2): not a policy
	}
	if v, err := strconv.Atoi(os.Getenv("DF85_MAXLIVE")); err == nil {
		l.opt.MaxLivePercent = v
	}
	for _, st := range strings.Split(os.Getenv("DF85_SCRIPT"), ",") {
		if st = strings.TrimSpace(st); st != "" {
			l.run(st)
		}
	}
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	l.reopen()
	n := 0
	for key, vs := range l.hist {
		_, got, err := l.s.GetObject("b", key)
		mustOK(t, err)
		if sha256.Sum256(got) != sha256.Sum256(vs[len(vs)-1]) {
			t.Fatalf("%s: current differs", key)
		}
		n++
		old, _, err := l.s.ListVersions("b", key)
		mustOK(t, err)
		if len(old) != len(vs)-1 {
			t.Fatalf("%s: %d historical versions, want %d", key, len(old), len(vs)-1)
		}
		for i, v := range old {
			man, err := l.s.readVerifiedManifest(v.manifestUUID, v.manifestSHA256)
			mustOK(t, err)
			b, err := l.s.readManifestRange(man, byteRange{0, man.TotalLength - 1})
			mustOK(t, err)
			if sha256.Sum256(b) != sha256.Sum256(vs[i]) {
				t.Fatalf("%s: historical version %d differs", key, i)
			}
			n++
		}
	}
	mustOK(t, l.s.Close())
	s, err = OpenStore(dir)
	mustOK(t, err)
	v, err := s.Verify(true)
	mustOK(t, err)
	if !v.OK() {
		t.Fatalf("verify -deep: %+v", v.Issues)
	}
	mustOK(t, s.Close())
	fmt.Printf("BACKLOG_CARRY_SPLITS=%d EXAMINED=%d\n", backlogCarrySplits.Load(), backlogCarryExamined.Load())
	fmt.Printf("DF85CHECK\treads=%d\tverify_deep=ok\tbyte_steps=%.0f\tbyte_hours=%.0f\twrite_bytes=%d\theap_sys=%d\n", n, l.byteT, l.byteC, l.written, ms.HeapSys)
}
