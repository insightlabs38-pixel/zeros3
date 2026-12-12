//go:build f30lab

// F30 lab: functional tests, crash harness and experiments.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// labOpen opens (or creates) a store and installs the typed-root closure.
func labOpen(t testing.TB, dir string, closure bool) (*Store, *xrStore) {
	t.Helper()
	s, err := OpenStore(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	x, err := newXR(s, 64<<20)
	if err != nil {
		t.Fatalf("xr: %v", err)
	}
	setClosure(closure)
	return s, x
}

func setClosure(on bool) {
	if !on {
		typedRootClosure = nil
		return
	}
	typedRootClosure = func(s *Store, bucket string, root [32]byte, add func(sum [32]byte, n int64)) (bool, error) {
		if bucket != xrBucket {
			return false, nil
		}
		raw, err := s.casRead(root)
		if err != nil {
			return true, err
		}
		x := &xrStore{s: s, bucket: xrBucket}
		return true, closureOfRoot(x, raw, func(sum [32]byte, n int64, node bool) error {
			add(sum, n)
			return nil
		})
	}
}

func envInt(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil {
		return v
	}
	return def
}

// ---------------------------------------------------------------------------
// functional checks (development; not evaluations)

func TestF30VolumeModel(t *testing.T) {
	for _, p := range []xmParams{{4096, 16}, {4096, 256}, {16384, 64}, {65536, 512}} {
		for _, mode := range []int{xdModeTree, xdModeLog} {
			for _, prof := range []string{"rand4k", "rand512", "churn", "sparse", "seq"} {
				name := fmt.Sprintf("p%d_f%d_m%d_%s", p.page, p.fan, mode, prof)
				t.Run(name, func(t *testing.T) {
					dir := t.TempDir()
					s, x := labOpen(t, dir, true)
					cap := uint64(64 << 20)
					if prof == "sparse" {
						cap = 1 << 40
					}
					pol := xdPolicy{mode: mode, sealBytes: 256 << 10, directMin: p.page}
					v, err := createVolume(x, "vol", cap, p, pol)
					if err != nil {
						t.Fatal(err)
					}
					m := newBModel(cap, uint64(p.page))
					ops := genBlock(prof, 7, cap, 300)
					touched := map[uint64]bool{}
					for i, o := range ops {
						switch o.Kind {
						case 'W':
							err = v.Write(bdata(o.Seed, o.Off, o.N), o.Off, o.FUA)
						case 'Z':
							err = v.WriteZeroes(o.Off, o.N, o.FUA)
						case 'T':
							err = v.Trim(o.Off, o.N)
						case 'F':
							err = v.Flush()
						}
						if err != nil {
							t.Fatalf("op %d %c: %v", i, o.Kind, err)
						}
						m.apply(o)
						if o.Kind != 'F' {
							for a := o.Off / 4096; a <= (o.Off+uint64(o.N))/4096; a++ {
								touched[a] = true
							}
						}
						if i%37 == 0 {
							checkPages(t, v, m, touched)
						}
					}
					checkPages(t, v, m, touched)
					s.Close()
					s2, x2 := labOpen(t, dir, true)
					defer s2.Close()
					v2, err := openVolume(x2, "vol", pol)
					if err != nil {
						t.Fatal(err)
					}
					checkPages(t, v2, m, touched)
					if err := v2.Write(make([]byte, 100), 0, false); !errors.Is(err, errXVAlign) {
						t.Fatalf("misaligned write: %v", err)
					}
					if err := v2.Write(make([]byte, 512), cap, false); !errors.Is(err, errXVRange) {
						t.Fatalf("out of range write: %v", err)
					}
				})
			}
		}
	}
}

func checkPages(t *testing.T, v *xvVolume, m *bmodel, touched map[uint64]bool) {
	t.Helper()
	buf := make([]byte, 4096)
	zero := make([]byte, 4096)
	for pi := range touched {
		if pi*4096+4096 > v.cap {
			continue
		}
		if err := v.Read(buf, pi*4096); err != nil {
			t.Fatalf("read page %d: %v", pi, err)
		}
		want := m.pages[pi]
		if want == nil {
			want = zero
		}
		if !bytes.Equal(buf, want) {
			t.Fatalf("page %d differs from model", pi)
		}
	}
}

func TestF30FSModel(t *testing.T) {
	seeds := envInt("F30_FS_SEEDS", 6)
	for _, part := range []bool{false, true} {
		for seed := 1; seed <= seeds; seed++ {
			t.Run(fmt.Sprintf("part%v_seed%d", part, seed), func(t *testing.T) {
				dir := t.TempDir()
				s, x := labOpen(t, dir, true)
				o := xfsOpts{page: xmParams{4096, 64}, maxNode: 4096, partitioned: part}
				f, err := mkfs(x, "fs", o)
				if err != nil {
					t.Fatal(err)
				}
				m := newFSModel()
				ops := genFS(uint64(seed), 600, 25)
				slots := map[int]int{}
				okc := map[string]int{}
				defer func() { t.Logf("ok ops %v commits %d", okc, f.Commits) }()
				for i, op := range ops {
					e1 := m.apply(op, nil)
					e2 := applyFS(f, slots, op)
					if e1 == nil {
						okc[op.Kind]++
					}
					if errClass(e1) != errClass(e2) {
						t.Fatalf("op %d %+v: model %v, fs %v", i, op, e1, e2)
					}
					if isSync(op) && e2 == nil {
						d, err := dumpFS(f)
						if err != nil {
							t.Fatal(err)
						}
						if d != m.dump() {
							t.Fatalf("op %d: dump differs\nfs:\n%s\nmodel:\n%s", i, d, m.dump())
						}
						if err := f.fsck(); err != nil {
							t.Fatalf("op %d: %v", i, err)
						}
					}
				}
				// close everything, sync, remount
				for k := range slots {
					applyFS(f, slots, fop{Kind: "close", FD: k})
					m.apply(fop{Kind: "close", FD: k}, nil)
				}
				if err := f.Sync(); err != nil {
					t.Fatal(err)
				}
				want := m.dump()
				s.Close()
				s2, x2 := labOpen(t, dir, true)
				defer s2.Close()
				f2, err := mount(x2, "fs", o)
				if err != nil {
					t.Fatal(err)
				}
				got, err := dumpFS(f2)
				if err != nil {
					t.Fatal(err)
				}
				if got != want {
					t.Fatalf("after remount:\n%s\nwant:\n%s", got, want)
				}
				if err := f2.fsck(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// openUnlinkedCase: an unlinked file stays readable through its descriptor,
// survives a sync as an orphan, and is reclaimed by the next mount.
func TestF30FSOpenUnlinked(t *testing.T) {
	dir := t.TempDir()
	s, x := labOpen(t, dir, true)
	o := xfsOpts{page: xmParams{4096, 64}, maxNode: 4096}
	f, err := mkfs(x, "fs", o)
	if err != nil {
		t.Fatal(err)
	}
	fd, err := f.Create("/x", 0o644, true, false)
	if err != nil {
		t.Fatal(err)
	}
	data := bdata(1, 0, 10000)
	if err := f.Write(fd, data, 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Unlink("/x"); err != nil {
		t.Fatal(err)
	}
	if err := f.Sync(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 10000)
	if n, err := f.Read(fd, buf, 0); err != nil || n != 10000 || !bytes.Equal(buf, data) {
		t.Fatalf("read unlinked: %d %v", n, err)
	}
	var orphans int
	f.mu.Lock()
	f.scanMeta([]byte("O"), func(k, v []byte) error { orphans++; return nil })
	f.mu.Unlock()
	if orphans != 1 {
		t.Fatalf("orphans %d", orphans)
	}
	s.Close() // "crash" with the descriptor open
	s2, x2 := labOpen(t, dir, true)
	defer s2.Close()
	f2, err := mount(x2, "fs", o)
	if err != nil {
		t.Fatal(err)
	}
	var inodes int
	f2.scanAllInodes(func(ino uint64, in *xfsInode) { inodes++ })
	orphans = 0
	f2.scanMeta([]byte("O"), func(k, v []byte) error { orphans++; return nil })
	if inodes != 1 || orphans != 0 {
		t.Fatalf("after mount: %d inodes %d orphans", inodes, orphans)
	}
}

// ---------------------------------------------------------------------------
// crash harness: a child process runs a workload and is killed at a chosen
// point; the parent recovers the store and checks it against the oracle.

type crashSpec struct {
	Dir       string `json:"dir"`
	Ack       string `json:"ack"`
	Kind      string `json:"kind"` // "block" or "fs"
	Profile   string `json:"profile"`
	Seed      uint64 `json:"seed"`
	Ops       int    `json:"ops"`
	Page      int    `json:"page"`
	Fan       int    `json:"fan"`
	Mode      int    `json:"mode"`
	Part      bool   `json:"part"`
	RecsFirst bool   `json:"recs_first"`
	Hook      string `json:"hook"`  // kill at this hook...
	HookN     int    `json:"hookn"` // ...on its Nth firing
	Sizes     string `json:"sizes"` // file sizes recorded before the kill
	Trace     string `json:"trace"`
}

const crashCap = 64 << 20

func crashBlockOps(sp crashSpec) []bop {
	if sp.Trace != "" {
		ops, err := traceBlock(sp.Trace, ".db", crashCap)
		if err != nil {
			panic(err)
		}
		return ops
	}
	return genBlock(sp.Profile, sp.Seed, crashCap, sp.Ops)
}

func crashFSOps(sp crashSpec) []fop {
	if sp.Trace != "" {
		ops, err := traceFS(sp.Trace, "/tmp/f30t")
		if err != nil {
			panic(err)
		}
		return ops
	}
	return genFS(sp.Seed, sp.Ops, 7)
}

func ackLine(path, line string) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		panic(err)
	}
	f.WriteString(line + "\n")
	f.Sync()
	f.Close()
}

// storeSizes records the size of every file under the store (for the
// persistence-subset variants).
func storeSizes(dir string) map[string]int64 {
	out := map[string]int64{}
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if info, err := d.Info(); err == nil {
				out[strings.TrimPrefix(p, dir+"/")] = info.Size()
			}
		}
		return nil
	})
	return out
}

func TestF30CrashChild(t *testing.T) {
	raw := os.Getenv("F30_CHILD")
	if raw == "" {
		t.Skip("crash child only")
	}
	var sp crashSpec
	if err := json.Unmarshal([]byte(raw), &sp); err != nil {
		t.Fatal(err)
	}
	s, err := OpenStore(sp.Dir)
	if err != nil {
		t.Fatal(err)
	}
	x, err := newXR(s, 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	armed := false
	hits := 0
	if sp.Hook != "" {
		testHook = func(p string) {
			if !armed {
				return
			}
			if (p == hookSegBeforeWrite || p == hookSegAfterSync) && sp.Sizes != "" {
				b, _ := json.Marshal(storeSizes(sp.Dir))
				os.WriteFile(sp.Sizes+"."+p, b, 0o644)
			}
			if p == hookTxnJournalSynced || p == hookAfterJournalSync {
				ackLine(sp.Ack, "jsync")
			}
			if p == sp.Hook {
				hits++
				if hits == sp.HookN {
					syscall.Kill(os.Getpid(), syscall.SIGKILL)
				}
			}
		}
	}
	switch sp.Kind {
	case "block":
		p := xmParams{sp.Page, sp.Fan}
		pol := xdPolicy{mode: sp.Mode, sealBytes: 64 << 10, directMin: sp.Page}
		v, err := createVolume(x, "vol", crashCap, p, pol)
		if err != nil {
			t.Fatal(err)
		}
		ackLine(sp.Ack, "ack 0")
		armed = true
		fl := 0
		for _, o := range crashBlockOps(sp) {
			switch o.Kind {
			case 'W':
				err = v.Write(bdata(o.Seed, o.Off, o.N), o.Off, o.FUA)
			case 'Z':
				err = v.WriteZeroes(o.Off, o.N, o.FUA)
			case 'T':
				err = v.Trim(o.Off, o.N)
			case 'F':
				err = v.Flush()
			}
			if err != nil {
				ackLine(sp.Ack, "err "+err.Error())
				os.Exit(4)
			}
			if o.Kind == 'F' || o.FUA {
				fl++
				ackLine(sp.Ack, fmt.Sprintf("ack %d", fl))
			}
		}
	case "fs":
		o := xfsOpts{page: xmParams{sp.Page, sp.Fan}, maxNode: 4096, partitioned: sp.Part, recsOnFirst: sp.RecsFirst}
		f, err := mkfs(x, "fs", o)
		if err != nil {
			t.Fatal(err)
		}
		ackLine(sp.Ack, "ack 0")
		armed = true
		slots := map[int]int{}
		m := newFSModel()
		syncs := 0
		for i, op := range crashFSOps(sp) {
			e1 := m.apply(op, nil)
			e2 := applyFS(f, slots, op)
			if errClass(e1) != errClass(e2) {
				ackLine(sp.Ack, fmt.Sprintf("semantic %d %s %s", i, errClass(e1), errClass(e2)))
				os.Exit(3)
			}
			if isSync(op) && e1 == nil {
				syncs++
				ackLine(sp.Ack, fmt.Sprintf("ack %d", syncs))
			}
		}
	}
	ackLine(sp.Ack, "done")
	os.Exit(0)
}

// modelBlockStates returns the oracle digest after each flush (index 0: empty).
func modelBlockStates(sp crashSpec) []string {
	m := newBModel(crashCap, uint64(sp.Page))
	out := []string{m.digest()}
	for _, o := range crashBlockOps(sp) {
		m.apply(o)
		if o.Kind == 'F' || o.FUA {
			out = append(out, m.digest())
		}
	}
	return out
}

func modelFSStates(sp crashSpec) []string {
	m := newFSModel()
	out := []string{m.dump()}
	for _, op := range crashFSOps(sp) {
		e := m.apply(op, nil)
		if isSync(op) && e == nil {
			// after a crash every descriptor is gone: the visible state is the
			// namespace (open-unlinked files are not visible anyway)
			out = append(out, m.dump())
		}
	}
	return out
}

type crashResult struct {
	Case      string `json:"case"`
	Variant   string `json:"variant"`
	LastAck   int    `json:"last_ack"`
	Matched   int    `json:"matched"` // state index matched (-1: none)
	OK        bool   `json:"ok"`
	Detail    string `json:"detail,omitempty"`
	ReachOK   bool   `json:"reach_ok"`
	Semantics bool   `json:"semantic_ok"`
	Class     string `json:"class"` // ok, refused-open (fail-closed), wrong-state
}

func readAcks(path string) (last int, sem string, done bool) {
	b, _ := os.ReadFile(path)
	for _, ln := range strings.Split(string(b), "\n") {
		switch {
		case strings.HasPrefix(ln, "ack "):
			last, _ = strconv.Atoi(ln[4:])
		case strings.HasPrefix(ln, "semantic"):
			sem = ln
		case ln == "done":
			done = true
		}
	}
	return
}

// checkRecovered opens a (possibly cut) store and matches it to the oracle.
func checkRecovered(t *testing.T, sp crashSpec, dir string, states []string, lastAck int) crashResult {
	r := crashResult{LastAck: lastAck, Matched: -1, Semantics: true}
	s, err := OpenStore(dir)
	if err != nil {
		r.Detail = "open: " + err.Error()
		r.Class = "refused-open"
		return r
	}
	defer s.Close()
	x, err := newXR(s, 0)
	if err != nil {
		r.Detail = err.Error()
		return r
	}
	setClosure(true)
	var got string
	switch sp.Kind {
	case "block":
		v, err := openVolume(x, "vol", xdPolicy{mode: sp.Mode, sealBytes: 64 << 10, directMin: sp.Page})
		if err != nil {
			r.Detail = "open volume: " + err.Error()
			return r
		}
		got, err = volumeDigest(v, crashCap)
		if err != nil {
			r.Detail = "read volume: " + err.Error()
			return r
		}
	case "fs":
		f, err := mount(x, "fs", xfsOpts{page: xmParams{sp.Page, sp.Fan}, maxNode: 4096, partitioned: sp.Part})
		if err != nil {
			r.Detail = "mount: " + err.Error()
			return r
		}
		got, err = dumpFS(f)
		if err != nil {
			r.Detail = "dump: " + err.Error()
			return r
		}
		if err := f.fsck(); err != nil {
			r.Detail = err.Error()
			return r
		}
	}
	for _, i := range []int{lastAck, lastAck + 1} {
		if i < len(states) && states[i] == got {
			r.Matched = i
		}
	}
	if r.Matched < 0 {
		for i, st := range states {
			if st == got {
				r.Detail = fmt.Sprintf("matches state %d outside {%d,%d}", i, lastAck, lastAck+1)
			}
		}
		if r.Detail == "" {
			r.Detail = "matches no oracle state"
		}
	}
	rr, err := s.reachabilityScan(false, nil)
	if err != nil {
		r.Detail += "; reach: " + err.Error()
	} else {
		r.ReachOK = rr.OK()
		if !rr.OK() && len(rr.Issues) > 0 {
			r.Detail += "; reach issue: " + rr.Issues[0].Detail
		}
	}
	r.OK = r.Matched >= 0 && r.ReachOK
	r.Class = "ok"
	if !r.OK {
		r.Class = "wrong-state"
	}
	return r
}

func f30CopyTree(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, src)
		tp := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(tp, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			l, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(l, tp)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, _ := d.Info()
		return os.WriteFile(tp, b, info.Mode().Perm())
	})
	if err != nil {
		t.Fatal(err)
	}
}

func runChild(t *testing.T, sp crashSpec) (int, string, bool) {
	b, _ := json.Marshal(sp)
	cmd := exec.Command(os.Args[0], "-test.run=^TestF30CrashChild$", "-test.timeout=600s")
	cmd.Env = append(os.Environ(), "F30_CHILD="+string(b))
	out, _ := cmd.CombinedOutput()
	last, sem, done := readAcks(sp.Ack)
	if sem != "" {
		return last, "SEMANTIC " + sem, done
	}
	if !done && !strings.Contains(string(out), "signal: killed") && cmd.ProcessState != nil && !cmd.ProcessState.Exited() {
		return last, "", done
	}
	if cmd.ProcessState != nil && cmd.ProcessState.Exited() && cmd.ProcessState.ExitCode() != 0 {
		return last, "child exit " + strconv.Itoa(cmd.ProcessState.ExitCode()) + ": " + lastLines(string(out), 5), done
	}
	return last, "", done
}

func lastLines(s string, n int) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	return strings.Join(ls, " | ")
}

// cutVariants enumerates persistence subsets of the bytes written after the
// recorded sizes: each grown file cut at fractions of its unsynced tail, and
// the tail overwritten with garbage; the journal also cut back to its last
// recorded sync.
func cutVariants(before map[string]int64, dir, only string, r *rand.Rand) []func(d string) (string, error) {
	now := storeSizes(dir)
	var out []func(d string) (string, error)
	out = append(out, func(d string) (string, error) { return "as-killed", nil })
	for f, sz := range now {
		b0, ok := before[f]
		if !ok {
			b0 = 0
		}
		if sz <= b0 || !strings.HasPrefix(f, only) {
			continue
		}
		f, b0, sz := f, b0, sz
		for _, frac := range []float64{0, 0.33, 0.66, -1} {
			cut := b0 + int64(float64(sz-b0)*frac)
			if frac < 0 {
				cut = sz - 1 - r.Int64N(max(1, min(512, sz-b0)))
				if cut < b0 {
					cut = b0
				}
			}
			out = append(out, func(d string) (string, error) {
				return fmt.Sprintf("cut %s @%d of [%d,%d)", f, cut, b0, sz), os.Truncate(filepath.Join(d, f), cut)
			})
		}
		out = append(out, func(d string) (string, error) {
			p := filepath.Join(d, f)
			fh, err := os.OpenFile(p, os.O_WRONLY, 0)
			if err != nil {
				return "", err
			}
			defer fh.Close()
			n := min(sz-b0, 4096)
			g := make([]byte, n)
			for i := range g {
				g[i] = byte(r.Uint32())
			}
			_, err = fh.WriteAt(g, sz-n)
			return fmt.Sprintf("garbage %s tail %d", f, n), err
		})
	}
	return out
}

// ---------------------------------------------------------------------------
// T2: what one multi-root submission promises

func TestF30MultiRoot(t *testing.T) {
	dir := t.TempDir()
	s, x := labOpen(t, dir, true)
	defer s.Close()
	put := func(key string, root []byte) error {
		var b xrBatch
		return x.commit(&b, xrRootUpdate{key: key, root: root})
	}
	if err := put("A", []byte("XRV1 a0")); err != nil {
		t.Fatal(err)
	}
	if err := put("B", []byte("XRV1 b0")); err != nil {
		t.Fatal(err)
	}
	fence := errors.New("fenced")
	// T2a: one member's condition fails, the other still commits
	var b xrBatch
	_, errs := x.commitRoots(&b, []xrRootUpdate{
		{key: "A", root: []byte("XRV1 a1")},
		{key: "B", root: []byte("XRV1 b1"), check: func(*objectEntry, bool) error { return fence }},
	})
	ra, _ := x.loadRoot("A")
	rb, _ := x.loadRoot("B")
	t.Logf("T2a: errs=%v A=%q B=%q", errs, ra, rb)
	partialA := errs[0] == nil && errs[1] != nil && string(ra) == "XRV1 a1" && string(rb) == "XRV1 b0"
	// T2b: the shared record travels with a member that fails
	var b2 xrBatch
	rec := []byte("shared record " + strconv.Itoa(rand.IntN(1<<30)))
	sum := x.put(&b2, xrKindData, rec)
	_, errs2 := x.commitRoots(&b2, []xrRootUpdate{
		{key: "A", root: []byte("XRV1 a2"), check: func(*objectEntry, bool) error { return fence }},
		{key: "B", root: append([]byte("XRV1 b2 -> "), sum[:]...)},
	})
	_, statErr := s.casStat(sum)
	rb2, _ := x.loadRoot("B")
	t.Logf("T2b: errs=%v B published=%v shared record present=%v", errs2, bytes.HasPrefix(rb2, []byte("XRV1 b2")), statErr == nil)
	dangling := errs2[0] != nil && errs2[1] == nil && bytes.HasPrefix(rb2, []byte("XRV1 b2")) && statErr != nil
	writeRaw(t, "t2_multiroot.json", map[string]any{
		"t2a_partial_commit": partialA, "t2a_errs": fmt.Sprint(errs),
		"t2b_dangling_reference": dangling, "t2b_errs": fmt.Sprint(errs2),
	})
	if !partialA || !dangling {
		t.Logf("expected both hazards to show; partial=%v dangling=%v", partialA, dangling)
	}
}

func writeRaw(t testing.TB, name string, v any) {
	d := os.Getenv("F30_RAW")
	if d == "" {
		return
	}
	b, _ := json.MarshalIndent(v, "", " ")
	if err := os.WriteFile(filepath.Join(d, name), append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func appendRaw(t testing.TB, name string, v any) {
	d := os.Getenv("F30_RAW")
	if d == "" {
		return
	}
	b, _ := json.Marshal(v)
	f, err := os.OpenFile(filepath.Join(d, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.Write(append(b, '\n'))
	f.Close()
}

// ---------------------------------------------------------------------------
// crash runner

type f30CrashCase struct {
	Name string
	Spec crashSpec
	Env  []string
}

func f30CrashCases(set string) []f30CrashCase {
	var out []f30CrashCase
	hooks := []string{hookSegBeforeSync, hookTxnUnitDurable, hookAfterJournalWriteBeforeSync, hookSegAfterSync, hookAfterJournalSync}
	seeds := []uint64{1, 2}
	ns := []int{3, 9, 21}
	if set == "confirm" {
		seeds = []uint64{1001, 1002}
		ns = []int{4, 13, 27}
	}
	type sub struct {
		name, kind, prof string
		mode             int
		part, recsFirst  bool
	}
	subs := []sub{
		{"blk-tree", "block", "churn", xdModeTree, false, false},
		{"blk-log", "block", "churn", xdModeLog, false, false},
		{"blk-sync", "block", "rand4k_sync", xdModeLog, false, false},
		{"fs-root", "fs", "", 0, false, false},
		{"fs-part", "fs", "", 0, true, false},
		{"fs-part-recs1", "fs", "", 0, true, true},
	}
	for _, pub := range []string{"txn", "split"} {
		for _, su := range subs {
			for _, seed := range seeds {
				for _, h := range hooks {
					if pub == "split" && (h == hookTxnUnitDurable) {
						continue
					}
					if pub == "txn" && (h == hookAfterJournalSync) {
						continue
					}
					for _, n := range ns {
						sp := crashSpec{Kind: su.kind, Profile: su.prof, Seed: seed, Ops: 400, Page: 4096, Fan: 64,
							Mode: su.mode, Part: su.part, RecsFirst: su.recsFirst, Hook: h, HookN: n}
						out = append(out, f30CrashCase{Name: fmt.Sprintf("%s/%s/s%d/%s/%d", pub, su.name, seed, h, n), Spec: sp,
							Env: []string{"ZEROS3_PUBLICATION=" + pub}})
					}
				}
			}
		}
	}
	return out
}

func TestF30Crash(t *testing.T) {
	set := os.Getenv("F30_CRASH_SET")
	if set == "" {
		t.Skip("set F30_CRASH_SET=dev|confirm")
	}
	filter := os.Getenv("F30_CRASH_FILTER")
	r := rand.New(rand.NewPCG(7, 30))
	cases := f30CrashCases(set)
	var nVar, nFail int
	for _, c := range cases {
		if filter != "" && !strings.Contains(c.Name, filter) {
			continue
		}
		work := t.TempDir()
		sp := c.Spec
		sp.Dir = filepath.Join(work, "store")
		sp.Ack = filepath.Join(work, "ack")
		sp.Sizes = filepath.Join(work, "sizes.json")
		b, _ := json.Marshal(sp)
		cmd := exec.Command(os.Args[0], "-test.run=^TestF30CrashChild$", "-test.timeout=600s")
		cmd.Env = append(append(os.Environ(), c.Env...), "F30_CHILD="+string(b))
		out, _ := cmd.CombinedOutput()
		last, sem, done := readAcks(sp.Ack)
		killed := cmd.ProcessState != nil && !cmd.ProcessState.Exited()
		if sem != "" || (!killed && !done) {
			nFail++
			appendRaw(t, "crash_"+set+".jsonl", crashResult{Case: c.Name, Variant: "child", LastAck: last, Detail: sem + " " + lastLines(string(out), 3)})
			t.Errorf("%s: child: %s %s", c.Name, sem, lastLines(string(out), 3))
			continue
		}
		var states []string
		if sp.Kind == "block" {
			states = modelBlockStates(sp)
		} else {
			states = modelFSStates(sp)
		}
		// Only bytes written after the last barrier that covers them may be
		// lost: the segment tail before its sync, the journal tail before its
		// sync. After a sync nothing is cut.
		var before map[string]int64
		var only string
		switch sp.Hook {
		case hookSegBeforeSync:
			if raw, err := os.ReadFile(sp.Sizes + "." + hookSegBeforeWrite); err == nil {
				json.Unmarshal(raw, &before)
			}
			only = "segments/"
		case hookAfterJournalWriteBeforeSync:
			if raw, err := os.ReadFile(sp.Sizes + "." + hookSegAfterSync); err == nil {
				json.Unmarshal(raw, &before)
			}
			only = "journal/"
		}
		variants := []func(d string) (string, error){func(d string) (string, error) { return "as-killed", nil }}
		if killed && before != nil {
			variants = cutVariants(before, sp.Dir, only, r)
		}
		for vi, v := range variants {
			vd := filepath.Join(work, fmt.Sprintf("v%d", vi))
			f30CopyTree(t, sp.Dir, vd)
			desc, err := v(vd)
			if err != nil {
				t.Fatal(err)
			}
			res := checkRecovered(t, sp, vd, states, last)
			res.Case, res.Variant = c.Name, desc
			if !killed {
				res.Variant = "completed"
			}
			nVar++
			if !res.OK {
				nFail++
				t.Logf("VIOLATION %s %s: %s", c.Name, desc, res.Detail)
			}
			appendRaw(t, "crash_"+set+".jsonl", res)
			os.RemoveAll(vd)
		}
	}
	t.Logf("crash set %s: %d cases, %d recovered states checked, %d violations", set, len(cases), nVar, nFail)
}

// TestF30TraceParse reports what a trace parses into (F30_PARSE: files).
func TestF30TraceParse(t *testing.T) {
	for _, p := range strings.Fields(os.Getenv("F30_PARSE")) {
		if strings.Contains(filepath.Base(p), "blk_") {
			ops, err := traceBlock(p, ".db", 1<<30)
			if err != nil {
				t.Fatal(err)
			}
			c := map[byte]int{}
			var bytes int64
			for _, o := range ops {
				c[o.Kind]++
				bytes += int64(o.N)
			}
			t.Logf("%s: %d ops W=%d T=%d F=%d bytes=%d", filepath.Base(p), len(ops), c['W'], c['T'], c['F'], bytes)
			continue
		}
		ops, err := traceFS(p, "/tmp/f30t")
		if err != nil {
			t.Fatal(err)
		}
		m := newFSModel()
		c := map[string]int{}
		okc := map[string]int{}
		for _, o := range ops {
			c[o.Kind]++
			if m.apply(o, nil) == nil {
				okc[o.Kind]++
			}
		}
		t.Logf("%s: %d ops %v ok %v", filepath.Base(p), len(ops), c, okc)
	}
}
