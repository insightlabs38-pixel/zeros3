package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu848() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func readBlob848(s *Store, r *authRecord, reserve bool) ([]byte, error) {
	var out []byte
	if reserve {
		var n int64
		for _, p := range r.Pieces {
			if p.Len < 0 || p.Len > 64<<20-n {
				n = 0
				break
			}
			n += p.Len
		}
		if n > 0 {
			out = make([]byte, 0, int(n))
		}
	}
	h := &packHandles{scratch: true}
	defer h.close()
	for _, p := range r.Pieces {
		b, e := s.casReadH(p.SHA, nil, h)
		if e != nil {
			b, e = s.casRead(p.SHA)
		}
		if e != nil {
			return nil, e
		}
		out = append(out, b...) // copy immediately since native scratch is borrowed.
	}
	return out, nil
}
func TestBacklogEnvelope848(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_848_ROOT")
	families := [][2]string{
		{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
		{"dex111-corpus/calendar-23.dex", "dex111-corpus/calendar-25.dex"},
		{"elf116-corpus/zstd-1.5.6.tar.gz", "elf116-corpus/zstd-1.5.7.tar.gz"},
	}
	for i, pair := range families {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			a, e := os.ReadFile(filepath.Join(work, pair[0]))
			if e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(work, pair[1]))
			if e != nil {
				t.Fatal(e)
			}
			shaA, shaB := sha256.Sum256(a), sha256.Sum256(b)
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for j, data := range [][]byte{a, b} {
				done := s.beginOp()
				ing, e := s.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
				if e == nil {
					_, e = s.commitIngested("b", fmt.Sprint(j), ing, "application/octet-stream", nil, putCondition{})
				}
				done()
				if e != nil {
					t.Fatal(e)
				}
			}
			ent, e := s.lookupObject("b", "0")
			if e != nil {
				t.Fatal(e)
			}
			man, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.authEnsurePin(&authObj{sha: shaA, man: man, bucket: "b", key: "0"}); e != nil {
				t.Fatal(e)
			}
			blob, bases, e := xdEncode([]xdSrc{{sha: shaA, data: a}}, b, 64<<10)
			if e != nil {
				t.Fatal(e)
			}
			k := s.newComponentSink()
			defer k.Abort()
			var ps []authPiece
			off := 0
			for _, end := range authPieceEnds(blob) {
				q := blob[off:end]
				sha := sha256.Sum256(q)
				if e = k.add(sha, q); e != nil {
					t.Fatal(e)
				}
				ps = append(ps, authPiece{sha, int64(len(q))})
				off = end
			}
			if e = k.Flush(); e != nil {
				t.Fatal(e)
			}
			r := &authRecord{SHA: shaB, Size: int64(len(b)), Gen: 1, Form: authFormDelta, Depth: 1, Bases: bases, Pieces: ps}
			if _, _, e = s.authProve(r, 2); e != nil {
				t.Fatal("actual native delta proof", e)
			}
			if e = s.authPublish(r); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			r, e = s.authLoad(shaB)
			if e != nil || r == nil || r.Form != authFormDelta {
				t.Fatal("actual native root", e)
			}
			packs := map[int32]bool{}
			packed := 0
			st := s.packSnap()
			for _, q := range r.Pieces {
				if loc, ok := st.lookup(q.SHA); ok {
					packed++
					packs[loc.pack] = true
				}
			}
			t.Logf("envelope848 family=%d pieces=%d packed=%d packs=%d bytes=%d native_bases=%d", i, len(r.Pieces), packed, len(packs), len(blob), len(bases))
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 3; j++ {
					mode := (rep + j) % 3
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := cpu848()
					done := s.beginRead()
					var got []byte
					if mode == 0 {
						got, e = s.authRecordBlob(r)
					} else {
						got, e = readBlob848(s, r, mode == 2)
					}
					done()
					wall := time.Since(start)
					cpu = cpu848() - cpu
					runtime.ReadMemStats(&z)
					if e != nil || !bytes.Equal(got, blob) {
						t.Fatal("exact native envelope bytes", e)
					}
					t.Logf("envelope848 timing family=%d rep=%d mode=%d pieces=%d bytes=%d alloc=%d cpu=%s wall=%s", i, rep, mode, len(r.Pieces), len(got), z.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
			for j, data := range [][]byte{a, b} {
				ent, m, e := s.headServed("b", fmt.Sprint(j))
				if e != nil || ent.size != int64(len(data)) {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, data) {
					t.Fatal("complete original", e)
				}
			}
			if v, e := s.Verify(true); e != nil || !v.OK() {
				t.Fatal(e, v.Issues)
			}
		})
	}
}
