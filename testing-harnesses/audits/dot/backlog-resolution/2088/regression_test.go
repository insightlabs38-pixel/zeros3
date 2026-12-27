package main

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu2088() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogStreamingCorpusTar2088(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2088"
	var fixture struct {
		IDs      []string `json:"ids"`
		Samples  int      `json:"samples"`
		Fixtures map[string]struct {
			Bytes int64  `json:"bytes"`
			SHA   string `json:"sha256"`
		} `json:"fixtures"`
	}
	b, e := os.ReadFile(filepath.Join(dir, "fixture.json"))
	must(e)
	must(json.Unmarshal(b, &fixture))
	type input struct {
		name, path string
		ids        []string
		sha        string
	}
	cases := []input{}
	for _, n := range []string{"real.tar", "real-reordered.tar"} {
		cases = append(cases, input{n, filepath.Join(dir, n), fixture.IDs, fixture.Fixtures[n].SHA})
	}
	// One large legitimate sample; different order uses exactly the same
	// canonical identity. Use the normal tar producer, not a fake header.
	for _, rev := range []bool{false, true} {
		f, e := os.Create(filepath.Join(t.TempDir(), "large.tar"))
		must(e)
		tw := tar.NewWriter(f)
		names := []string{"a", "b"}
		if rev {
			names[0], names[1] = names[1], names[0]
		}
		for _, n := range names {
			const size = 16 << 20
			must(tw.WriteHeader(&tar.Header{Name: "big." + n, Mode: 0644, Size: size, Typeflag: tar.TypeReg}))
			p := bytes.Repeat([]byte(n), 32<<10)
			for i := 0; i < size/len(p); i++ {
				_, e := tw.Write(p)
				must(e)
			}
		}
		must(tw.Close())
		must(f.Close())
		cases = append(cases, input{fmt.Sprintf("large-reversed-%t", rev), f.Name(), nil, ""})
	}
	read := func(q input, new bool) ([]*cpRec, string, int64, int64, int64) {
		t.Helper()
		f, e := os.Open(q.path)
		must(e)
		defer f.Close()
		st, e := f.Stat()
		must(e)
		it := &cpItem{Path: "dataset.tar", Size: st.Size()}
		h := sha256.New()
		src := io.TeeReader(io.NewSectionReader(f, 0, it.Size), h)
		runtime.GC()
		var m, n runtime.MemStats
		runtime.ReadMemStats(&m)
		start, ct := time.Now(), cpu2088()
		var recs []*cpRec
		if new {
			recs, e = cpIndexTarStream(it, f, src)
		} else {
			recs, e = cpIndexTar(it, src)
		}
		must(e)
		_, e = io.Copy(io.Discard, src)
		must(e)
		it.SHA256 = hex.EncodeToString(h.Sum(nil))
		elapsed, cpu := time.Since(start), cpu2088()-ct
		runtime.ReadMemStats(&n)
		return recs, it.SHA256, cpu, elapsed.Nanoseconds(), int64(n.TotalAlloc - m.TotalAlloc)
	}
	var priorLarge [32]byte
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	for i, q := range cases {
		t.Run(q.name, func(t *testing.T) {
			old, sh, _, _, _ := read(q, false)
			new, sh2, _, _, _ := read(q, true)
			if sh != sh2 || q.sha != "" && sh != q.sha || !bytes.Equal(cpEncodePage(old), cpEncodePage(new)) {
				t.Fatal("exact canonical records and item hash", sh, sh2)
			}
			if i < 2 {
				if len(new) != fixture.Samples {
					t.Fatal("upstream sample count")
				}
				for j, r := range new {
					if hex.EncodeToString(r.id[:]) != q.ids[j] {
						t.Fatal("independent Python sample", j)
					}
				}
			}
			if i == 2 {
				priorLarge = new[0].id
			}
			if i == 3 && new[0].id != priorLarge {
				t.Fatal("large canonical order")
			}
			for pair := 0; pair < 4; pair++ {
				for step := 0; step < 2; step++ {
					candidate := (pair+step)%2 != 0
					got, hash, cpu, wall, alloc := read(q, candidate)
					if hash != sh || !bytes.Equal(cpEncodePage(got), cpEncodePage(old)) {
						t.Fatal("repeat identity")
					}
					t.Logf("actual tar %s pair=%d stream=%t sample-count=%d cpu=%d wall=%d alloc=%d", q.name, pair, candidate, len(got), cpu, wall, alloc)
				}
			}
			if i < 2 {
				root, e := s.FileTreeCreate()
				must(e)
				w, e := s.FileTreeOpen(root.Tree, root.Gen)
				must(e)
				dst, e := w.OpenFile("dataset.tar", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
				must(e)
				src, e := os.Open(q.path)
				must(e)
				buf := make([]byte, 1<<20)
				at := int64(0)
				for {
					n, e := src.Read(buf)
					if n > 0 {
						nn, err := dst.WriteAt(buf[:n], at)
						must(err)
						if nn != n {
							t.Fatal("short native write")
						}
						at += int64(n)
					}
					if e == io.EOF {
						break
					}
					must(e)
				}
				must(src.Close())
				must(dst.Close())
				root, e = w.Commit()
				must(e)
				must(w.Close())
				cr, e := s.CorpusBuild(context.Background(), CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: "tar"})
				must(e)
				g, e := s.cpOpen(cr.Tree, cr.Generation)
				must(e)
				var actual []*cpRec
				for p := range g.head.Pages {
					l, e := g.page(p)
					must(e)
					actual = append(actual, l...)
				}
				g.close()
				if !bytes.Equal(cpEncodePage(actual), cpEncodePage(old)) {
					t.Fatal("native actual corpus records differ")
				}
				verify, e := s.CorpusVerify(context.Background(), cr.Tree, cr.Generation)
				must(e)
				if !verify.OK {
					t.Fatal(verify.Problems)
				}
			}
		})
	}
	// Exact errors on duplicate names and truncation in ordinary tar.
	var dup bytes.Buffer
	tw := tar.NewWriter(&dup)
	must(cpTarFile(tw, "bad.a", []byte("one")))
	must(cpTarFile(tw, "bad.a", []byte("two")))
	must(tw.Close())
	for _, p := range [][]byte{dup.Bytes(), dup.Bytes()[:514]} {
		it := &cpItem{Path: "bad.tar", Size: int64(len(p))}
		_, x := cpIndexTar(it, bytes.NewReader(p))
		_, y := cpIndexTarStream(it, bytes.NewReader(p), bytes.NewReader(p))
		if x == nil || y == nil {
			t.Fatalf("malformed local input accepted: %v %v", x, y)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
