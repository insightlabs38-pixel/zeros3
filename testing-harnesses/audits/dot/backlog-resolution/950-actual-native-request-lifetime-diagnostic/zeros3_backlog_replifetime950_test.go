package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
)

type lifetime950 struct {
	*storeRepSource
	mu                                 sync.Mutex
	lastID                             [32]byte
	end                                int64
	calls, virtual, eligible, repeated int
	logical, repeatLogical             int64
	seen                               map[[32]byte]int
}

func (l *lifetime950) ReadAt(id [32]byte, p []byte, off int64) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.calls++
	d := l.desc(id)
	if d != nil && off >= 0 && off < d.Size && len(p) > 0 {
		l.virtual++
		sequential := id == l.lastID && off == l.end
		offsets := d.offsets()
		i := sort.Search(len(d.Refs), func(k int) bool { return offsets[k+1] > off })
		if i < len(d.Refs) && !sequential && len(p) <= 16<<10 && int64(len(p)) <= offsets[i+1]-off {
			r := d.Refs[i]
			l.eligible++
			l.logical += int64(r.Len)
			if l.seen[r.SHA] > 0 {
				l.repeated++
				l.repeatLogical += int64(r.Len)
			}
			l.seen[r.SHA]++
		}
	}
	n, e := l.storeRepSource.ReadAt(id, p, off)
	if d != nil && len(p) > 0 {
		l.lastID = id
		l.end = off + int64(n)
	}
	return n, e
}
func TestBacklogRepLifetime950(t *testing.T) {
	w := os.Getenv("ZEROS3_BACKLOG_950_ROOT")
	for _, v := range []struct {
		name, path string
		tar        bool
		canon      bool
	}{
		{"virtual-ELF-TAR", "exe71/6a8f18084021014b79f5b379c56c77554baa746e/zeros3", true, false},
		{"virtual-CLDR-TAR", "ingest84/corpus/real-cldr-crd-concat", true, false},
		{"KISS-APK", "dex111-corpus/kiss-228.apk", false, true},
		{"zstd-targz", "elf116-corpus/zstd-1.5.7.tar.gz", false, true},
		{"wide-Parquet", "pq245-study/fixtures/wide-1024-stats.parquet", false, false},
		{"SST", "sst117/fixtures/zstd-source4k.sst", false, false},
	} {
		t.Run(v.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(w, v.path))
			if e != nil {
				t.Fatal(e)
			}
			if v.tar {
				if len(raw) < 32<<20 {
					t.Fatal("source")
				}
				var b bytes.Buffer
				tw := tar.NewWriter(&b)
				if e = tw.WriteHeader(&tar.Header{Name: "body.bin", Mode: 0600, Size: 32 << 20}); e != nil {
					t.Fatal(e)
				}
				if _, e = tw.Write(raw[:32<<20]); e != nil {
					t.Fatal(e)
				}
				if e = tw.Close(); e != nil {
					t.Fatal(e)
				}
				raw = b.Bytes()
			}
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer func() { s.Close() }()
			s.setRepMode(repModePrefer)
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			put := func(key string, r io.Reader, n int64) manifestV1 {
				done := s.beginOp()
				ing, e := s.ingestStream(r, true, ingestOptions{size: n, overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
				o, e := s.lookupObject("b", key)
				if e != nil {
					t.Fatal(e)
				}
				m, e := s.readVerifiedManifest(o.manifestUUID, o.manifestSHA256)
				if e != nil {
					t.Fatal(e)
				}
				return m
			}
			man := put("source", bytes.NewReader(raw), int64(len(raw)))
			var root *repRoot
			var cm manifestV1
			var canonSHA [32]byte
			var canonSize int64
			if v.canon {
				c := &repCanon{}
				defer c.close()
				root, _, e = s.repConstructOpt(man, nil, nil, 0, false, nil, c, false)
				if e != nil {
					t.Skipf("native construction unavailable: %v", e)
				}
				if c.File != nil {
					cm = put("canonical", io.NewSectionReader(c.File, 0, c.Size), c.Size)
					canonSHA = c.SHA
					canonSize = c.Size
				}
			} else {
				root, e = s.loadRepRoot(man.ManifestUUID)
				if e != nil {
					if v.tar {
						t.Fatal(e)
					}
					root, _, e = s.repConstructOpt(man, nil, nil, 0, false, nil, nil, false)
					if e != nil {
						t.Skipf("native noncanonical construction unavailable: %v", e)
					}
				}
			}
			if root == nil {
				t.Skip("no native root")
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			co := defaultCompactOptions()
			co.TargetBytes = 2 << 20
			co.MinBytes = 1
			co.Compress = true
			co.PackSmall = true
			if _, e = compactStore(dir, co); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			for _, q := range []struct {
				name   string
				off, n int64
			}{
				{"whole", 0, int64(len(raw))}, {"head4k", 0, min(4096, int64(len(raw)))}, {"mid4k", int64(len(raw) / 2), min(4096, int64(len(raw)/2))}, {"tail4k", max(0, int64(len(raw))-4096), min(4096, int64(len(raw)))}, {"middle1m", int64(len(raw) / 3), min(1<<20, int64(len(raw))-int64(len(raw)/3))},
			} {
				src := &lifetime950{storeRepSource: s.newRepSource(root.Descs, nil), seen: map[[32]byte]int{}}
				env := &repEnv{Src: src, Limits: repProdLimits}
				var closeBody func()
				if canonSize > 0 {
					plain := s.newAuthObjAt(cm)
					closeBody = plain.close
					env.Body = func(id [32]byte, n int64) (io.ReaderAt, error) {
						if id != canonSHA || n != canonSize {
							return nil, fmt.Errorf("canonical body identity")
						}
						return plain, nil
					}
				}
				tr := &packTrace{}
				s.packTrace = tr
				call, e := env.open(root.Rep)
				if e != nil {
					t.Fatal(e)
				}
				var out bytes.Buffer
				if q.name == "whole" {
					n, sum, e := env.reconstruct(root.Rep, &out)
					if e != nil || n != root.ObjSize || sum != root.ObjSHA {
						t.Fatal("whole", e)
					}
				} else {
					produce, e := repRangeCached(call, q.off, q.n)
					if e != nil {
						t.Fatal(e)
					}
					if produce == nil {
						t.Logf("lifetime950 family=%s mode=%s unavailable", v.name, q.name)
						src.close()
						if closeBody != nil {
							closeBody()
						}
						s.packTrace = nil
						continue
					}
					if e = produce(&out); e != nil {
						t.Fatal(e)
					}
				}
				if !bytes.Equal(out.Bytes(), raw[q.off:q.off+q.n]) || sha256.Sum256(out.Bytes()) != sha256.Sum256(raw[q.off:q.off+q.n]) {
					t.Fatal("native exact", q.name)
				}
				src.close()
				if closeBody != nil {
					closeBody()
				}
				s.packTrace = nil
				t.Logf("lifetime950 family=%s kind=%d mode=%s size=%d calls=%d virtual=%d eligible=%d repeat=%d logical=%d repeatlogical=%d stored=%d readats=%d", v.name, call.Rep.Kind, q.name, q.n, src.calls, src.virtual, src.eligible, src.repeated, src.logical, src.repeatLogical, tr.StoredBytes.Load(), tr.ReadAts.Load())
			}
			vr, e := s.Verify(true)
			if e != nil || !vr.OK() {
				t.Fatal("deep", e, vr.Issues)
			}
		})
	}
}
