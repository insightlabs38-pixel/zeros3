package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"syscall"
	"testing"
	"time"
)

type pass828 struct{ io.ReaderAt }

func cpu828() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}

func Tar828(t *testing.T, data []byte, entries int) []byte {
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for i := 0; i < entries; i++ {
		n := 128
		off := (i * 19391) % (len(data) - n)
		body := data[off : off+n]
		if i%256 == 0 || i == entries-1 {
			var compressed bytes.Buffer
			z := gzip.NewWriter(&compressed)
			at := (i * 2017) % (len(data) - (128 << 10))
			if _, e := z.Write(data[at : at+(128<<10)]); e != nil {
				t.Fatal(e)
			}
			if e := z.Close(); e != nil {
				t.Fatal(e)
			}
			body = compressed.Bytes()
			if len(body) < splMinUnit {
				t.Fatal("nested fixture below threshold")
			}
		}
		if e := tw.WriteHeader(&tar.Header{Name: fmt.Sprintf("source/%06d", i), Mode: 0600, Size: int64(len(body)), Typeflag: tar.TypeReg}); e != nil {
			t.Fatal(e)
		}
		if _, e := tw.Write(body); e != nil {
			t.Fatal(e)
		}
	}
	if e := tw.Close(); e != nil {
		t.Fatal(e)
	}
	return buf.Bytes()
}
func TestBacklogTarSplice828(t *testing.T) {
	data, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_828_ROOT"), "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"))
	if e != nil || len(data) < 1<<20 {
		t.Fatal(e)
	}
	for _, n := range []int{128, 512, 2048} {
		if os.Getenv("ZEROS3_828_RACE_SMALL") != "" && n > 512 {
			continue
		}
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			raw := Tar828(t, data, n)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModeOff)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			done := s.beginOp()
			ing, e := s.ingestStream(bytes.NewReader(raw), true, ingestOptions{size: int64(len(raw)), overlapFlush: true})
			if e == nil {
				_, e = s.commitIngested("b", "series.tar", ing, "application/x-tar", nil, putCondition{})
			}
			done()
			if e != nil {
				t.Fatal(e)
			}
			s.sealSegments()
			_, man, e := s.HeadObject("b", "series.tar")
			if e != nil {
				t.Fatal(e)
			}
			for rep := 0; rep < 3 && (rep == 0 || os.Getenv("ZEROS3_828_RACE_SMALL") == ""); rep++ {
				var roots [2][32]byte
				var cans [2][32]byte
				var mems [2]map[[32]byte][]byte
				var counts [2]SpliceStats
				var sizes [2]int64
				for j := 0; j < 2; j++ {
					m := (rep + j) % 2
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					tr := &packTrace{}
					if os.Getenv("ZEROS3_828_RACE_SMALL") == "" {
						s.packTrace = tr
					}
					ra := s.newManifestReaderAt(man)
					mem := map[[32]byte][]byte{}
					var root *repRoot
					var canon *repCanon
					st := &counts[m]
					at := time.Now()
					cpu := cpu828()
					if m == 0 {
						root, canon, e = s.spliceConstruct(man, pass828{ra}, 0, mem, splOpts{}, st)
					} else {
						root, canon, e = s.spliceConstruct(man, ra, 0, mem, splOpts{}, st)
					}
					used, elapsed := cpu828()-cpu, time.Since(at)
					ra.close()
					if os.Getenv("ZEROS3_828_RACE_SMALL") == "" {
						s.packTrace = nil
					}
					runtime.ReadMemStats(&b)
					if e != nil || root == nil || canon == nil || st.Built != 1 || st.Children < 1 {
						t.Fatal("native splice construction", m, e, st)
					}
					roots[m] = root.Rep
					cans[m] = canon.SHA
					sizes[m] = canon.Size
					mems[m] = mem
					src := s.newRepSource(root.Descs, nil)
					src.mem = mem
					env := &repEnv{Src: src, Limits: repProdLimits, Body: func(sha [32]byte, n int64) (io.ReaderAt, error) {
						if sha != canon.SHA || n != canon.Size {
							return nil, errRepMissing
						}
						return canon.File, nil
					}}
					var out bytes.Buffer
					lenOut, sum, e := env.reconstruct(root.Rep, &out)
					src.close()
					canon.close()
					if e != nil || lenOut != int64(len(raw)) || sum != sha256.Sum256(raw) || !bytes.Equal(out.Bytes(), raw) {
						t.Fatal("exact native complete splice replay", m, e)
					}
					t.Logf("splice828 entries=%d rep=%d mode=%d archive=%d children=%d plain=%d table=%d pack_calls=%d pack_chunks=%d pack_stored=%d alloc=%d cpu=%s wall=%s", n, rep, m, len(raw), st.Children, st.PlainBytes, st.TableBytes, tr.ReadAts.Load(), tr.Chunks.Load(), tr.StoredBytes.Load(), b.TotalAlloc-a.TotalAlloc, used, elapsed)
				}
				if roots[0] != roots[1] || cans[0] != cans[1] || sizes[0] != sizes[1] || !reflect.DeepEqual(mems[0], mems[1]) || !reflect.DeepEqual(counts[0], counts[1]) {
					t.Fatal("exact native root/canonical/table/stats across window", n, rep, counts)
				}
			}
			if q, e := s.Verify(true); e != nil || !q.OK() {
				t.Fatal(e, q.Issues)
			}
		})
	}
}

type failProbe828 struct {
	data  []byte
	calls int
}

func (f *failProbe828) ReadAt(p []byte, off int64) (int, error) {
	f.calls++
	if len(p) > 512 {
		return 0, io.ErrUnexpectedEOF
	}
	return bytes.NewReader(f.data).ReadAt(p, off)
}
func TestBacklogTarUnitFallback828(t *testing.T) {
	data := bytes.Repeat([]byte("ordinary test source"), 8192)
	f := &failProbe828{data: data}
	c := &tarUnitProbe{ra: f, size: int64(len(data)), lo: -1}
	b := make([]byte, 512)
	n, e := c.ReadAt(b, 127)
	if e != nil || n != 512 || !bytes.Equal(b, data[127:639]) || len(c.buf) != 0 || f.calls != 2 {
		t.Fatal(n, e, f.calls)
	}
	stopped := false
	r := &failProbe828{data: data}
	q := &tarUnitProbe{ra: r, size: int64(len(data)), lo: -1, stopped: func() bool { return stopped }}
	stopped = true
	if n, e = q.ReadAt(b, 640); n != 512 || e != nil || r.calls != 1 {
		t.Fatal("stopped direct", n, e, r.calls)
	}
}
