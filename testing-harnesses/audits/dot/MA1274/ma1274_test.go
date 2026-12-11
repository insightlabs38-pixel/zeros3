package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func ma1274CPU() int64 {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return (r.Utime.Sec+r.Stime.Sec)*1e9 + (r.Utime.Usec+r.Stime.Usec)*1e3
}

type ma1274At struct {
	io.ReaderAt
	n int64
}

func (a *ma1274At) ReadAt(p []byte, off int64) (int, error) {
	n, e := a.ReaderAt.ReadAt(p, off)
	a.n += int64(n)
	return n, e
}

func TestMA1274SnapshotBuilder(t *testing.T) {
	g1CDCSpecific(t, "layout")
	old := smallObjectSegments
	smallObjectSegments = false
	t.Cleanup(func() { smallObjectSegments = old })
	for _, lane := range []string{"raw", "blocked", "native"} {
		t.Run(lane, func(t *testing.T) {
			corpus := map[string][]byte{"first": b5Text(121100, 3<<20), "second": b5Text(121101, 2<<20)}
			if lane == "raw" {
				for k, path := range map[string]string{"first": "../../lr430/inputs/curl-8.14.1.tar.gz", "second": "../../lr442/inputs/pingora-0.6.0.tar.gz", "third": "../../ma1171/inputs/sqlite-autoconf-3550000.tar.gz"} {
					data, e := os.ReadFile(path)
					mustOK(t, e)
					corpus[k] = data
				}
			}
			var root string
			if lane == "native" {
				root = df23Native(t, corpus)
			} else {
				root = t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				b5PutAll(t, s, corpus)
				mustOK(t, s.Close())
				if lane == "blocked" {
					b5Repack(t, root, repackOptions{BlockLog: 14, TargetBytes: 4 << 20})
				}
				_, e = tierMove(root, tierMoveOptions{From: tierHot, To: tierCold, All: true, Apply: true})
				mustOK(t, e)
			}
			s, e := OpenStore(root)
			mustOK(t, e)
			type pack struct {
				f        *os.File
				info     packInfo
				snapshot []byte
			}
			var files []pack
			for _, p := range s.packSnap().packs {
				if p.tier == tierCold {
					f, e := os.Open(p.path)
					mustOK(t, e)
					if p.size > remotePartBytes {
						f.Close()
						t.Fatal("unexpected large pack in bounded snapshot fixture", p.size)
					}
					data, e := io.ReadAll(io.NewSectionReader(f, 0, p.size))
					mustOK(t, e)
					if int64(len(data)) != p.size {
						t.Fatal("snapshot length differs")
					}
					files = append(files, pack{f, p, data})
				}
			}
			if len(files) == 0 {
				t.Fatal("no cold packs")
			}
			captured := int64(0)
			for _, p := range files {
				captured += int64(len(p.snapshot))
			}
			var expected [][]byte
			for pair := 0; pair < 6; pair++ {
				for slot := 0; slot < 2; slot++ {
					mode := (pair + slot) % 2
					var a, b runtime.MemStats
					runtime.GC()
					runtime.ReadMemStats(&a)
					cpuStart, t0 := ma1274CPU(), time.Now()
					var out [][]byte
					logical, native := int64(0), int64(0)
					for _, p := range files {
						for _, align := range []int64{0, 8193} {
							var read io.ReaderAt = p.f
							if mode == 1 {
								read = bytes.NewReader(p.snapshot)
							}
							counter := &ma1274At{ReaderAt: read}
							raw, e := buildRemoteReadIndex(counter, p.info.size, p.info.id, align)
							mustOK(t, e)
							logical += counter.n
							if mode == 0 {
								native += counter.n
							}
							out = append(out, raw)
						}
					}
					cpu, wall := ma1274CPU()-cpuStart, time.Since(t0)
					runtime.ReadMemStats(&b)
					if pair == 0 && slot == 0 {
						expected = out
					} else {
						for i := range expected {
							if !bytes.Equal(out[i], expected[i]) {
								t.Fatal("index bytes changed", i)
							}
						}
					}
					rd, tab, dict, indexBytes := 0, 0, 0, 0
					hash := sha256.New()
					for _, raw := range out {
						if len(raw) == 0 {
							continue
						}
						indexBytes += len(raw)
						hash.Write(raw)
						ri, e := parseRemoteReadIndex(raw)
						mustOK(t, e)
						for _, entry := range ri.entries {
							switch entry.kind {
							case remoteReadRaw:
								rd++
							case remoteReadTable:
								tab++
							case remoteReadRecord:
								dict++
							}
						}
					}
					if lane == "raw" && rd == 0 || lane != "raw" && tab == 0 || lane == "native" && dict == 0 {
						t.Fatal("control not exercised", rd, tab, dict)
					}
					t.Logf("lane=%s pair=%d mode=%d packs=%d raw=%d tables=%d dicts=%d index_bytes=%d cpu=%d wall=%d alloc=%d mallocs=%d sha=%x captured=%d logical=%d native=%d", lane, pair, mode, len(files), rd, tab, dict, indexBytes, cpu, wall, b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs, hash.Sum(nil), captured, logical, native)
				}
			}
			for _, p := range files {
				mustOK(t, p.f.Close())
			}
			mustOK(t, s.Close())
			backend := newDF22Remote(t)
			s = df23Offload(t, root, backend, "")
			h, signer := newTestServerAndSignerFor(t, s)
			srv := httptest.NewServer(h)
			for k, body := range corpus {
				for i := 0; i < 8; i++ {
					a := len(body)/2 + i*114876%int(len(body)/3)
					r := doSignedRequest(t, srv.Client(), srv.URL, signer, "GET", "/b/"+k, nil, map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", a, a+4095)})
					got, e := io.ReadAll(r.Body)
					r.Body.Close()
					mustOK(t, e)
					if r.StatusCode != 206 || !bytes.Equal(got, body[a:a+4096]) {
						t.Fatal("signed bytes changed", k, i)
					}
				}
			}
			srv.Close()
			mustOK(t, s.Close())
			closeRemoteStore(root)
		})
	}
}
