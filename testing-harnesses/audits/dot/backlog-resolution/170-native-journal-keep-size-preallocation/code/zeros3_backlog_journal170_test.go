package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func journal170IO() int64 {
	b, e := os.ReadFile("/proc/self/io")
	if e != nil {
		return -1
	}
	for _, l := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(l, "write_bytes:") {
			n, e := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(l, "write_bytes:")), 10, 64)
			if e == nil {
				return n
			}
		}
	}
	return -1
}
func journal170File(f *os.File) (int64, int64, error) {
	st, e := f.Stat()
	if e != nil {
		return 0, 0, e
	}
	var alloc int64
	if x, ok := st.Sys().(*syscall.Stat_t); ok {
		alloc = x.Blocks * 512
	}
	return st.Size(), alloc, nil
}
func journal170Read(t *testing.T, s *Store, id string, sha [32]byte, want []byte) {
	t.Helper()
	m, e := s.servedManifest(id, sha)
	if e != nil {
		t.Fatal(e)
	}
	r := s.openBodyReaderFor(m, byteRange{0, int64(len(want)) - 1}, false)
	defer r.close()
	var got []byte
	for {
		p, e := r.next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		got = append(got, p...)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("exact historical/current body mismatch")
	}
}
func TestBacklogJournal170(t *testing.T) {
	root := os.Getenv("ZEROS3_LZRC131_ROOT")
	raw, e := os.ReadFile(filepath.Join(root, "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	if len(raw) < 3<<20 {
		t.Fatal("fixture")
	}
	for _, fs := range []struct{ name, dir string }{{"workspace", root}, {"tmpfs", "/tmp"}} {
		t.Run(fs.name, func(t *testing.T) {
			for _, format := range []string{"default", "j2"} {
				t.Run(format, func(t *testing.T) {
					if format == "j2" {
						t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
					} else {
						t.Setenv("ZEROS3_JOURNAL_FORMAT", "")
					}
					for rep := 0; rep < 2; rep++ {
						for k := 0; k < 2; k++ {
							prealloc := (rep+k)%2 == 1
							t.Run(fmt.Sprintf("%d/%t", rep, prealloc), func(t *testing.T) {
								dir, e := os.MkdirTemp(fs.dir, "native-journal170-")
								if e != nil {
									t.Fatal(e)
								}
								defer os.RemoveAll(dir)
								s, e := OpenStore(dir)
								if e != nil {
									t.Fatal(e)
								}
								defer func() { s.Close() }()
								if e = s.CreateBucket("b"); e != nil {
									t.Fatal(e)
								}
								initialSize, initialAlloc, e := journal170File(s.journal.f)
								if e != nil {
									t.Fatal(e)
								}
								beforeWrite := journal170IO()
								start, cpu := time.Now(), heat93CPU()
								if prealloc {
									const keepSize = 1 // FALLOC_FL_KEEP_SIZE: no new visible logical journal bytes
									off := (initialSize + 4095) &^ 4095
									if e = syscall.Fallocate(int(s.journal.f.Fd()), keepSize, off, 8<<20); e != nil {
										t.Skipf("actual filesystem does not admit reservation: %v", e)
									}
									n, a, e := journal170File(s.journal.f)
									if e != nil || n != initialSize {
										t.Fatal("reservation changed logical journal", n, e)
									}
									t.Logf("reservation logical=%d allocated_before=%d after=%d", n, initialAlloc, a)
								}
								reserveWall, reserveCPU := time.Since(start), heat93CPU()-cpu
								beginWrite := journal170IO()
								start, cpu = time.Now(), heat93CPU()
								var lat []int64
								var expected = map[string][]byte{}
								put := func(i int) {
									key := fmt.Sprintf("key/%02d", i%32)
									off := i * 1531
									q := raw[off : off+1024]
									start := time.Now()
									done := s.beginOp()
									ing, e := s.ingestStream(bytes.NewReader(q), true, ingestOptions{size: int64(len(q)), overlapFlush: true})
									if e == nil {
										_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
									}
									done()
									if e != nil {
										t.Fatal(e)
									}
									lat = append(lat, time.Since(start).Nanoseconds())
									expected[key] = q
								}
								for i := 0; i < 1024; i++ {
									put(i)
								}
								wall, used := time.Since(start), heat93CPU()-cpu
								endWrite := journal170IO()
								finalSize, finalAlloc, e := journal170File(s.journal.f)
								if e != nil {
									t.Fatal(e)
								}
								slices.Sort(lat)
								t.Logf("prealloc=%t rep=%d grouped=%t reservation_wall=%s reservation_cpu=%s put_wall=%s put_cpu=%s p50_ns=%d p95_ns=%d p99_ns=%d write_bytes=%d reserve_write_bytes=%d journal_size=%d journal_alloc=%d", prealloc, rep, s.journal.group != nil, reserveWall, reserveCPU, wall, used, lat[len(lat)/2], lat[len(lat)*95/100], lat[len(lat)*99/100], endWrite-beginWrite, beginWrite-beforeWrite, finalSize, finalAlloc)
								if e = s.Close(); e != nil {
									t.Fatal(e)
								}
								s, e = OpenStore(dir)
								if e != nil {
									t.Fatal(e)
								}
								n, a, e := journal170File(s.journal.f)
								if e != nil || n != finalSize {
									t.Fatal("reopen logical size", n, e)
								}
								t.Logf("reopen logical=%d allocated=%d", n, a)
								for i := 1024; i < 1056; i++ {
									put(i)
								}
								for key, q := range expected {
									hs, obj, e := s.ListVersions("b", key)
									if e != nil || obj == nil || len(hs) != 32 {
										t.Fatal("history count", key, len(hs), e)
									}
									if obj.size != int64(len(q)) {
										t.Fatal("current size")
									}
									// Exact native current body and each retained historical version, in original ordered sequence.
									oi, e := strconv.Atoi(strings.TrimPrefix(key, "key/"))
									if e != nil {
										t.Fatal(e)
									}
									for j, h := range hs {
										i := oi + j*32
										rawVersion := raw[i*1531 : i*1531+1024]
										journal170Read(t, s, h.manifestUUID, h.manifestSHA256, rawVersion)
									}
									journal170Read(t, s, obj.manifestUUID, obj.manifestSHA256, q)
								}
								heat93Verify(t, s)
							})
						}
					}
				})
			}
		})
	}
}
