//go:build df236lab

package main

// DF236 lab (go test -tags df236lab -run TestDF236Lab -v): what a record collection costs against the ways a consumer keeps
// keyed records in this store today, on two workloads:
//
//	repo    the files of testing-harnesses/deep-frontier in real commits of this repository: key = path, value = bytes;
//	        the first commit is one dense load (6.6k records, 97 MB), each later one a sparse batch of what it changed
//	orders  50k rows of an order table (key order/N, about 200 bytes of JSON): sparse updates, dense updates of 30%, appends
//
// Arms, each in a store of its own, applied generation by generation in turn (same host, interleaved):
//
//	rec, rec2   a record collection, a batch per generation (rec2: the same again, the A/A of timing)
//	obj         an object per key, a snapshot of the bucket per generation (catalogs, DF182)
//	file        one object per generation holding every record (sorted, length-prefixed): a file rewritten per change
//	tree        a file tree (DF150, the same node map) with a file per key, a commit per generation
//	rec-2k/16k  orders only: the collection with other node sizes (format bounds)
//
// It prints per arm: bytes on disk after all generations and after keeping only the last one and collecting, time per
// generation (median and largest), point reads and a range scan at the head, and for rec the export and import of the history.
// disk-last is after three online passes (section 13d2), the store then closed.

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

type df236Gen struct {
	puts map[string][]byte
	dels []string
}

// df236RepoGens reads the generations of the repository workload with one git process for all blobs.
func df236RepoGens(t *testing.T, n int) []df236Gen {
	t.Helper()
	git := func(args ...string) []byte {
		b, err := exec.Command("git", args...).Output()
		mustOK(t, err)
		return b
	}
	const dir = "testing-harnesses/deep-frontier"
	commits := strings.Fields(string(git("log", "--format=%H", "-n", fmt.Sprint(n), "--", dir)))
	slices.Reverse(commits)
	type want struct {
		gen  int
		path string
		blob string
	}
	var wants []want
	var gens []df236Gen
	for i, c := range commits {
		g := df236Gen{puts: map[string][]byte{}}
		var lines []string
		if i == 0 {
			lines = strings.Split(strings.TrimSpace(string(git("ls-tree", "-r", c, "--", dir))), "\n")
		} else {
			lines = strings.Split(strings.TrimSpace(string(git("diff-tree", "-r", "--no-renames", commits[i-1], c, "--", dir))), "\n")
		}
		for _, l := range lines {
			if l == "" {
				continue
			}
			meta, path, _ := strings.Cut(l, "\t")
			f := strings.Fields(meta)
			if i == 0 {
				wants = append(wants, want{i, path, f[2]})
				continue
			}
			if f[4] == "D" {
				g.dels = append(g.dels, path)
			} else if f[1] != "160000" {
				wants = append(wants, want{i, path, f[3]})
			}
		}
		gens = append(gens, g)
	}
	cmd := exec.Command("git", "cat-file", "--batch")
	var in bytes.Buffer
	for _, w := range wants {
		in.WriteString(w.blob + "\n")
	}
	cmd.Stdin = &in
	out, err := cmd.Output()
	mustOK(t, err)
	r := bufio.NewReader(bytes.NewReader(out))
	for _, w := range wants {
		head, err := r.ReadString('\n')
		mustOK(t, err)
		var sum, typ string
		var size int
		fmt.Sscanf(head, "%s %s %d", &sum, &typ, &size)
		b := make([]byte, size+1) // and the newline after it
		_, err = io.ReadFull(r, b)
		mustOK(t, err)
		gens[w.gen].puts[w.path] = b[:size]
	}
	return gens
}

// df236OrderGens: a dense load, sparse updates, a dense update of 30%, appends, sparse updates again.
func df236OrderGens() []df236Gen {
	r := rand.New(rand.NewPCG(236, 50))
	row := func(i, v int) []byte {
		return fmt.Appendf(nil, `{"id":%d,"customer":"c%05d","status":"%s","total_cents":%d,"items":%d,"updated":"2026-12-%02dT%02d:%02d:00Z","note":"%s"}`,
			i, r.IntN(20000), []string{"new", "paid", "shipped", "closed"}[v%4], r.IntN(1<<20), 1+r.IntN(9), 1+v%28, r.IntN(24), r.IntN(60), strings.Repeat("x", r.IntN(80)))
	}
	n := 50000
	key := func(i int) string { return fmt.Sprintf("order/%08d", i) }
	var gens []df236Gen
	g := df236Gen{puts: map[string][]byte{}}
	for i := range n {
		g.puts[key(i)] = row(i, 0)
	}
	gens = append(gens, g)
	sparse := func(v int) {
		for range 10 {
			g := df236Gen{puts: map[string][]byte{}}
			for range 20 {
				i := r.IntN(n)
				g.puts[key(i)] = row(i, v)
			}
			gens = append(gens, g)
		}
	}
	sparse(1)
	for range 2 {
		g := df236Gen{puts: map[string][]byte{}}
		for i := range n {
			if r.IntN(10) < 3 {
				g.puts[key(i)] = row(i, 2)
			}
		}
		gens = append(gens, g)
	}
	for range 5 {
		g := df236Gen{puts: map[string][]byte{}}
		for range 1000 {
			g.puts[key(n)] = row(n, 0)
			n++
		}
		gens = append(gens, g)
	}
	sparse(3)
	return gens
}

// df236Arm keeps the records of a workload one way.
type df236Arm struct {
	name  string
	dir   string
	s     *Store
	id    string    // rec
	ft    *FileTree // tree
	snaps []string  // obj
	gens  int
	times []time.Duration
	grew  []int64 // bytes on disk each generation added
	cur   map[string][]byte
	setup func() // before the store opens (bounds)
	reset func()
}

func (a *df236Arm) apply(t *testing.T, g df236Gen) {
	t.Helper()
	for k, v := range g.puts {
		a.cur[k] = v
	}
	for _, k := range g.dels {
		delete(a.cur, k)
	}
	if a.setup != nil {
		a.setup()
		defer a.reset()
	}
	before := df236DiskBytes(a.dir)
	t0 := time.Now()
	switch {
	case strings.HasPrefix(a.name, "rec"):
		var b RecordBatch
		for _, k := range slices.Sorted(maps.Keys(g.puts)) {
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: g.puts[k]})
		}
		for _, k := range g.dels {
			b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
		}
		for len(b.Ops) > 0 { // a batch is bounded; a load of more is several
			n := min(len(b.Ops), 20000)
			part := RecordBatch{Ops: b.Ops[:n]}
			_, err := a.s.RecordsCommit(a.id, &part)
			mustOK(t, err)
			b.Ops = b.Ops[n:]
		}
	case a.name == "obj":
		for k, v := range g.puts {
			_, err := a.s.PutObject("b", k, v, "application/octet-stream", nil)
			mustOK(t, err)
		}
		for _, k := range g.dels {
			mustOK(t, a.s.DeleteObject("b", k))
		}
		a.snaps = append(a.snaps, df140Snap(t, a.s, "b"))
	case a.name == "file":
		var buf bytes.Buffer
		for _, k := range slices.Sorted(maps.Keys(a.cur)) {
			buf.Write(binary.AppendUvarint(nil, uint64(len(k))))
			buf.WriteString(k)
			buf.Write(binary.AppendUvarint(nil, uint64(len(a.cur[k]))))
			buf.Write(a.cur[k])
		}
		_, err := a.s.PutObject("b", fmt.Sprintf("gen/%04d", a.gens), buf.Bytes(), "application/octet-stream", nil)
		mustOK(t, err)
	case a.name == "tree":
		for _, k := range slices.Sorted(maps.Keys(g.puts)) {
			mustOK(t, a.ft.MkdirAll(filepath.Dir("/"+k), 0o755))
			df150Put(t, a.ft, "/"+k, g.puts[k])
		}
		for _, k := range g.dels {
			mustOK(t, a.ft.Remove("/"+k))
		}
		df150Commit(t, a.ft)
	}
	a.times = append(a.times, time.Since(t0))
	a.grew = append(a.grew, df236DiskBytes(a.dir)-before)
	a.gens++
}

func df236DiskBytes(dir string) (n int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if rel, _ := filepath.Rel(dir, p); err == nil && !d.IsDir() && !strings.HasPrefix(rel, "tmp/") {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

func df236Bounds(target int) (func(), func()) {
	var saved [3]int
	return func() {
			saved = [3]int{recNodeMin, recNodeTarget, recNodeMax}
			recNodeMin, recNodeTarget, recNodeMax = target/4, target, target*8
		}, func() {
			recNodeMin, recNodeTarget, recNodeMax = saved[0], saved[1], saved[2]
		}
}

func TestDF236Lab(t *testing.T) {
	for _, w := range []struct {
		name string
		gens func() []df236Gen
		arms []string
	}{
		{"repo", func() []df236Gen { return df236RepoGens(t, 60) }, []string{"rec", "rec2", "obj", "file", "tree"}},
		{"orders", df236OrderGens, []string{"rec", "rec2", "obj", "file", "tree", "rec-2k", "rec-16k"}},
	} {
		gens := w.gens()
		var logical int64
		for _, g := range gens {
			for _, v := range g.puts {
				logical += int64(len(v))
			}
		}
		var arms []*df236Arm
		for _, name := range w.arms {
			a := &df236Arm{name: name, dir: t.TempDir(), cur: map[string][]byte{}}
			switch name {
			case "rec-2k":
				a.setup, a.reset = df236Bounds(2 << 10)
			case "rec-16k":
				a.setup, a.reset = df236Bounds(16 << 10)
			}
			s := b4OpenMaint(t, a.dir)
			a.s = s
			if strings.HasPrefix(name, "rec") {
				r, err := s.RecordsCreate("")
				mustOK(t, err)
				a.id = r.ID
			} else if name == "tree" {
				a.ft = df150New(t, s)
			} else {
				mustOK(t, s.CreateBucket("b"))
			}
			arms = append(arms, a)
		}
		for i, g := range gens {
			for k := range arms { // interleaved, the order turning each generation
				arms[(i+k)%len(arms)].apply(t, g)
			}
		}
		t.Logf("== %s: %d generations, %d bytes of values put, %d records at the end", w.name, len(gens), logical, len(arms[0].cur))
		t.Logf("%-8s %11s %11s %9s %9s %9s %9s %10s %9s %10s", "arm", "disk", "disk-last", "load", "rest-med", "rest-max", "grew-med", "grew-sum", "get-head", "scan-1000")
		for _, a := range arms {
			disk := df236DiskBytes(a.dir)
			rest := slices.Clone(a.times[1:])
			slices.Sort(rest)
			grew := slices.Clone(a.grew[1:])
			slices.Sort(grew)
			var grewSum int64
			for _, g := range grew {
				grewSum += g
			}
			// point reads and a scan at the head
			r := rand.New(rand.NewPCG(1, 1))
			keys := slices.Sorted(maps.Keys(a.cur))
			var get, scan time.Duration
			if a.setup != nil {
				a.setup()
			}
			switch {
			case strings.HasPrefix(a.name, "rec"):
				rd, err := a.s.RecordsOpen(a.id, 0)
				mustOK(t, err)
				t0 := time.Now()
				for range 500 {
					k := keys[r.IntN(len(keys))]
					v, ok, err := rd.Get(k)
					if err != nil || !ok || !bytes.Equal(v, a.cur[k]) {
						t.Fatalf("%s: get %q", a.name, k)
					}
				}
				get = time.Since(t0) / 500
				t0 = time.Now()
				n := 0
				_, err = rd.Scan(RecordsScan{From: keys[len(keys)/2], Limit: 1000, Values: true}, func(Record) error { n++; return nil })
				mustOK(t, err)
				scan = time.Since(t0)
				rd.Close()
			case a.name == "obj":
				t0 := time.Now()
				for range 500 {
					k := keys[r.IntN(len(keys))]
					_, v, err := a.s.GetObject("b", k)
					if err != nil || !bytes.Equal(v, a.cur[k]) {
						t.Fatalf("obj: get %q: %v", k, err)
					}
				}
				get = time.Since(t0) / 500
				t0 = time.Now()
				page, err := a.s.ListObjectsV2("b", "", "", keys[len(keys)/2], 1000)
				mustOK(t, err)
				for _, o := range page.contents {
					_, _, err := a.s.GetObject("b", o.key)
					mustOK(t, err)
				}
				scan = time.Since(t0)
			case a.name == "tree":
				read := func(k string) []byte {
					h, err := a.ft.OpenFile("/"+k, os.O_RDONLY, 0)
					mustOK(t, err)
					defer h.Close()
					st, err := h.Stat()
					mustOK(t, err)
					b := make([]byte, st.Size)
					if n, err := h.ReadAt(b, 0); n != len(b) && err != nil {
						t.Fatalf("tree: read %q: %v", k, err)
					}
					return b
				}
				t0 := time.Now()
				for range 500 {
					k := keys[r.IntN(len(keys))]
					if !bytes.Equal(read(k), a.cur[k]) {
						t.Fatalf("tree: get %q", k)
					}
				}
				get = time.Since(t0) / 500
				// a range of 1000 from the middle: list the directory of the middle key, read the files after it in order
				t0 = time.Now()
				from := keys[len(keys)/2]
				ents, err := a.ft.ReadDir(filepath.Dir("/" + from))
				mustOK(t, err)
				n := 0
				for _, e := range ents {
					p := strings.TrimPrefix(filepath.Join(filepath.Dir("/"+from), filepath.Base(e.Path)), "/")
					if e.Type == 0 && p >= from && n < 1000 {
						read(p)
						n++
					}
				}
				scan = time.Since(t0)
				if n < 1000 {
					t.Logf("tree: the range read %d files (only the middle key's directory)", n)
				}
			}
			if a.reset != nil {
				a.reset()
			}
			// only the last generation kept, then collected offline
			switch {
			case strings.HasPrefix(a.name, "rec"):
				_, err := a.s.RecordsRetain(a.id, 1)
				mustOK(t, err)
			case a.name == "obj":
				for _, id := range a.snaps[:len(a.snaps)-1] {
					mustOK(t, a.s.deleteSnapshot(id))
				}
			case a.name == "tree":
				_, err := a.s.FileTreeRetain(a.ft.id, 1)
				mustOK(t, err)
				mustOK(t, a.ft.Close())
			case a.name == "file":
				for i := range a.gens - 1 {
					mustOK(t, a.s.DeleteObject("b", fmt.Sprintf("gen/%04d", i)))
				}
			}
			// online collection and repacking, as a serving store has them: three passes, because records written in the
			// active segment are reclaimed only after it is sealed (the first pass looks at it, the second seals it as
			// quiet, DF72, the third repacks the sealed pack); with two the orders arm kept its 30 MB segment
			for range 3 {
				_, err := a.s.maintainOnline(t.Context(), b4Opts())
				mustOK(t, err)
			}
			mustOK(t, a.s.Close())
			last := df236DiskBytes(a.dir)
			t.Logf("%-8s %11d %11d %9v %9v %9v %9d %10d %9v %10v", a.name, disk, last, a.times[0].Round(time.Millisecond), rest[len(rest)/2].Round(time.Microsecond),
				rest[len(rest)-1].Round(time.Millisecond), grew[len(grew)/2], grewSum, get.Round(time.Microsecond), scan.Round(time.Microsecond))
		}
		// export and import of a collection's whole history (before retention), and an increment of the last ten generations
		a := &df236Arm{name: "rec", dir: t.TempDir(), cur: map[string][]byte{}}
		s, err := OpenStore(a.dir)
		mustOK(t, err)
		a.s = s
		root, err := s.RecordsCreate("")
		mustOK(t, err)
		a.id = root.ID
		for _, g := range gens {
			a.apply(t, g)
		}
		gl, _ := s.RecordsGenerations(a.id)
		f, err := os.Create(filepath.Join(t.TempDir(), "all.zrx"))
		mustOK(t, err)
		t0 := time.Now()
		st, err := s.RecordsExport(f, a.id, 0, 0)
		mustOK(t, err)
		exp := time.Since(t0)
		var inc bytes.Buffer
		ist, err := s.RecordsExport(&inc, a.id, gl[len(gl)-11], 0)
		mustOK(t, err)
		mustOK(t, f.Close())
		d, err := OpenStore(t.TempDir())
		mustOK(t, err)
		src, err := os.Open(f.Name())
		mustOK(t, err)
		t0 = time.Now()
		im, err := d.RecordsImport(bufio.NewReaderSize(src, 1<<20), false)
		mustOK(t, err)
		imp := time.Since(t0)
		src.Close()
		h1, _ := s.RecordsRootAt(a.id, 0)
		h2, err := d.RecordsRootAt(a.id, 0)
		mustOK(t, err)
		if h1.Commitment() != h2.Commitment() || len(im.Generations) != len(gl) {
			t.Fatalf("import: %+v", im)
		}
		t.Logf("rec export: %d generations, %d bytes (%d nodes %d B, %d chunks %d B) in %v; import %v; last 10 generations: %d bytes (%d nodes %d B, %d chunks %d B)",
			len(gl), st.Bytes, st.Nodes, st.NodeBytes, st.Chunks, st.ChunkBytes, exp.Round(time.Millisecond), imp.Round(time.Millisecond),
			ist.Bytes, ist.Nodes, ist.NodeBytes, ist.Chunks, ist.ChunkBytes)
		// a diff of adjacent generations of the head, and of the first and the last
		t0 = time.Now()
		df, err := s.RecordsDiff(a.id, gl[len(gl)-2], "", 0, false)
		mustOK(t, err)
		adj := time.Since(t0)
		t0 = time.Now()
		dl, err := s.RecordsDiff(a.id, gl[1], "", 0, false)
		mustOK(t, err)
		t.Logf("rec diff: last two generations %d changes, %d nodes read, %v; the load and the last %d changes, %d nodes read, %v",
			len(df.Changes), df.NodesRead, adj.Round(time.Microsecond), len(dl.Changes), dl.NodesRead, time.Since(t0).Round(time.Millisecond))
		mustOK(t, s.Close())
		mustOK(t, d.Close())
	}
}

// TestDF236ExternalReader (go test -tags df236lab -run TestDF236ExternalReader -v): an independent reader, code/zrx_read.py
// (Python standard library, no zeros3 code), decodes a full export file of a local collection and must give every
// generation's records exactly as the store's own scans do: mixed key and value lengths (empty, inline, just past the inline
// bound, chunked, a value shared by keys), binary keys, sparse and dense updates, deletes, a deleted generation.
func TestDF236ExternalReader(t *testing.T) {
	py, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("no python3")
	}
	s, err := OpenStore(t.TempDir())
	mustOK(t, err)
	defer s.Close()
	root, err := s.RecordsCreate("external reader")
	mustOK(t, err)
	r := rand.New(rand.NewPCG(236, 7))
	val := func() []byte {
		var n int
		switch r.IntN(6) {
		case 0:
			n = 0
		case 1:
			n = 1 << 10 // the inline bound
		case 2:
			n = 1<<10 + 1
		case 3:
			n = 64<<10 + r.IntN(200<<10)
		default:
			n = r.IntN(300)
		}
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		return b
	}
	shared := val()
	keys := []string{}
	for gen := range 12 {
		b := RecordBatch{}
		switch {
		case gen == 0 || gen == 6: // dense
			for i := range 1500 {
				k := fmt.Sprintf("row/%05d", i)
				if gen == 0 {
					keys = append(keys, k)
				}
				b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: val()})
			}
			b.Ops = append(b.Ops, RecordOp{Op: "put", Key: "\x00bin\xff" + fmt.Sprint(gen), Value: shared},
				RecordOp{Op: "put", Key: "same/" + fmt.Sprint(gen), Value: shared})
		default: // sparse: a few puts and deletes
			seen := map[string]bool{}
			for range 20 {
				k := keys[r.IntN(len(keys))]
				if seen[k] {
					continue
				}
				seen[k] = true
				if r.IntN(4) == 0 {
					b.Ops = append(b.Ops, RecordOp{Op: "delete", Key: k})
				} else {
					b.Ops = append(b.Ops, RecordOp{Op: "put", Key: k, Value: val()})
				}
			}
		}
		_, err := s.RecordsCommit(root.ID, &b)
		mustOK(t, err)
	}
	gens, err := s.RecordsGenerations(root.ID)
	mustOK(t, err)
	mustOK(t, s.RecordsDeleteGeneration(root.ID, gens[3]))
	var want strings.Builder
	gens, _ = s.RecordsGenerations(root.ID)
	for _, g := range gens {
		rd, err := s.RecordsOpen(root.ID, g)
		mustOK(t, err)
		h := sha256.New()
		var n, kb, vb int64
		after := ""
		for {
			next, err := rd.Scan(RecordsScan{After: after, Values: true}, func(rec Record) error {
				var w [8]byte
				binary.LittleEndian.PutUint32(w[:4], uint32(len(rec.Key)))
				h.Write(w[:4])
				h.Write([]byte(rec.Key))
				binary.LittleEndian.PutUint64(w[:], uint64(len(rec.Value)))
				h.Write(w[:])
				h.Write(rec.Value)
				n, kb, vb = n+1, kb+int64(len(rec.Key)), vb+int64(len(rec.Value))
				return nil
			})
			mustOK(t, err)
			if next == "" {
				break
			}
			after = next
		}
		rd.Close()
		fmt.Fprintf(&want, "%d %d %d %d %x\n", g, n, kb, vb, h.Sum(nil))
	}
	f := filepath.Join(t.TempDir(), "c.zrx")
	out, err := os.Create(f)
	mustOK(t, err)
	st, err := s.RecordsExport(out, root.ID, 0, 0)
	mustOK(t, err)
	mustOK(t, out.Close())
	script, err := filepath.Abs("testing-harnesses/deep-frontier/DF236/code/zrx_read.py")
	mustOK(t, err)
	t0 := time.Now()
	got, err := exec.Command(py, "-I", script, f).CombinedOutput()
	if err != nil {
		t.Fatalf("zrx_read.py: %v\n%s", err, got)
	}
	if string(got) != want.String() {
		t.Fatalf("the external reader disagrees:\n%s\nwant\n%s", got, want.String())
	}
	t.Logf("external reader: %d generations, %d bytes (%d nodes, %d chunks) decoded in %v, every record equal", len(gens), st.Bytes, st.Nodes, st.Chunks, time.Since(t0).Round(time.Millisecond))
	// a damaged byte anywhere is refused
	b, err := os.ReadFile(f)
	mustOK(t, err)
	b[len(b)/2] ^= 1
	mustOK(t, os.WriteFile(f, b, 0o644))
	if got, err := exec.Command(py, "-I", script, f).CombinedOutput(); err == nil {
		t.Fatalf("a damaged export was read: %s", got)
	}
}
