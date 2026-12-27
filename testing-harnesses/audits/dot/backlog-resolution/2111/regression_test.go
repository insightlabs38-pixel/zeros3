package main

import (
	"archive/tar"
	"context"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"math/rand"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type hashWriter2111 struct {
	h hash.Hash
	n int64
}

func (w *hashWriter2111) Write(p []byte) (int, error) {
	n, e := w.h.Write(p)
	w.n += int64(n)
	return n, e
}
func cpu2111() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1000
}
func TestBacklogSampleSpool2111(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	makeSource := func(name string, files map[string]io.Reader, mode string) *CorpusBuilt {
		t.Helper()
		root, e := s.FileTreeCreate()
		must(e)
		w, e := s.FileTreeOpen(root.Tree, root.Gen)
		must(e)
		buf := make([]byte, 1<<20)
		for name, rd := range files {
			f, e := w.OpenFile(name, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0644)
			must(e)
			at := int64(0)
			for {
				n, e := rd.Read(buf)
				if n > 0 {
					m, x := f.WriteAt(buf[:n], at)
					must(x)
					if m != n {
						t.Fatal("short native write")
					}
					at += int64(n)
				}
				if e == io.EOF {
					break
				}
				must(e)
			}
			must(f.Close())
		}
		root, e = w.Commit()
		must(e)
		must(w.Close())
		b, e := s.CorpusBuild(context.Background(), CorpusBuild{Version: corpusAPI, Tree: newUUIDv7(), Create: true, Sources: []CorpusSource{{Tree: root.Tree, Gen: root.Gen}}, Samples: mode})
		must(e)
		return b
	}
	large := makeSource("large", map[string]io.Reader{"big.a": io.LimitReader(rand.New(rand.NewSource(2102)), 64<<20), "big.b": io.LimitReader(rand.New(rand.NewSource(2103)), 32<<20)}, "files")
	if large.Samples != 1 {
		t.Fatal("multipart large sample")
	}
	real, e := os.Open("/tmp/zs-resume/studies/2088/real.tar")
	must(e)
	small := makeSource("real", map[string]io.Reader{"real.tar": real}, "tar")
	must(real.Close())
	for _, q := range []struct {
		name string
		b    *CorpusBuilt
	}{{"large-multipart", large}, {"real-small", small}} {
		t.Run(q.name, func(t *testing.T) {
			h, e := s.cpOpen(q.b.Tree, q.b.Generation)
			must(e)
			payload := h.head.Bytes
			h.close()
			var oracle [32]byte
			var oracleLen int64
			spoolDir := t.TempDir()
			for pair := 0; pair < 3; pair++ {
				for step := 0; step < 3; step++ {
					arm := (pair + step) % 3
					bounded := arm != 0
					spool := arm == 2
					out := &hashWriter2111{h: sha256.New()}
					runtime.GC()
					var m, n runtime.MemStats
					runtime.ReadMemStats(&m)
					start, ct := time.Now(), cpu2111()
					var logical, spoolIO int64
					if !bounded {
						must(s.CorpusStream(context.Background(), CorpusQuery{Tree: q.b.Tree, Generation: q.b.Generation, Count: -1}, out, nil))
						logical = payload
					} else {
						g, e := s.cpOpen(q.b.Tree, q.b.Generation)
						must(e)
						tw := tar.NewWriter(out)
						buf := make([]byte, 256<<10)
						last := ""
						must(g.walk(context.Background(), CorpusPlan{}, 0, -1, func(pos int64, r *cpRec) error {
							// Verify the entire sample before output. Use exactly the same
							// immutable generation readers for the second, bounded body pass.
							h := sha256.New()
							h.Write([]byte(corpusSampleV))
							var file *os.File
							if spool {
								file, e = os.CreateTemp(spoolDir, "verified-sample-*")
								if e != nil {
									return e
								}
								defer func() { file.Close(); os.Remove(file.Name()) }()
							}
							var stored int64
							rs := make([]*FileTreeFileReader, len(r.parts))
							for i, p := range r.parts {
								f, e := g.rd.Open(corpusData + p.item.Path)
								if e != nil {
									return e
								}
								rs[i] = f
								fmt.Fprintf(h, "%s\n%d\n", p.name, p.n)
								if f.Info.Size != p.item.Size {
									return fmt.Errorf("native item size mismatch")
								}
								var dst io.Writer = h
								if spool {
									dst = io.MultiWriter(h, file)
								}
								n, e := io.CopyBuffer(dst, io.NewSectionReader(f, p.off, p.n), buf)
								if e != nil {
									return e
								}
								if n != p.n {
									return io.ErrUnexpectedEOF
								}
								logical += n
								if spool {
									spoolIO += n
								}
							}
							var sum [32]byte
							h.Sum(sum[:0])
							if sum != r.id {
								return fmt.Errorf("sample identity mismatch")
							}
							key := r.key
							if key == last {
								key = fmt.Sprintf("%s~%d", key, pos)
							}
							last = key
							for i, p := range r.parts {
								if e := tw.WriteHeader(&tar.Header{Name: key + "." + p.name, Mode: 0644, Size: p.n, ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg}); e != nil {
									return e
								}
								var rd io.Reader = io.NewSectionReader(rs[i], p.off, p.n)
								if spool {
									rd = io.NewSectionReader(file, stored, p.n)
								}
								n, e := io.CopyBuffer(tw, rd, buf)
								if e != nil {
									return e
								}
								if n != p.n {
									return io.ErrUnexpectedEOF
								}
								if spool {
									stored += n
									spoolIO += n
								} else {
									logical += n
								}
							}
							return nil
						}))
						must(tw.Close())
						g.close()
					}
					wall, cpu := time.Since(start), cpu2111()-ct
					runtime.ReadMemStats(&n)
					var sum [32]byte
					out.h.Sum(sum[:0])
					if pair == 0 && step == 0 {
						oracle, oracleLen = sum, out.n
					} else if sum != oracle || out.n != oracleLen {
						t.Fatal("ordinary native tar output identity")
					}
					t.Logf("actual %s pair=%d arm=%d payload=%d output=%d logical-range-input=%d spool-IO=%d cpu=%d wall=%d alloc=%d", q.name, pair, arm, payload, out.n, logical, spoolIO, cpu, wall.Nanoseconds(), n.TotalAlloc-m.TotalAlloc)
				}
			}
		})
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
