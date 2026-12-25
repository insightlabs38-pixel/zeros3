package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu851() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func (s *Store) authRecordBlobStock851(r *authRecord) ([]byte, error) {
	var out []byte
	for _, p := range r.Pieces {
		b, err := s.casRead(p.SHA)
		if err != nil {
			return nil, err
		}
		out = append(out, b...)
	}
	return out, nil
}
func TestBacklogEnvelope851(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_851_ROOT")
	families := [][2]string{
		{"wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt", "wholetrace47/corpus/410606201f1b97f87b007ecedd0cd6629031b185.go.txt"},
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
			if i == 0 {
				a = a[:32<<10]
				b = b[:32<<10]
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
			t.Logf("envelope851 family=%d pieces=%d packed=%d packs=%d bytes=%d native_bases=%d", i, len(r.Pieces), packed, len(packs), len(blob), len(bases))
			for rep := 0; rep < 6; rep++ {
				for j := 0; j < 2; j++ {
					mode := (rep + j) % 2
					runtime.GC()
					var a, z runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					cpu := cpu851()
					done := s.beginRead()
					var got []byte
					if mode == 0 {
						got, e = s.authRecordBlobStock851(r)
					} else {
						got, e = s.authRecordBlob(r)
					}
					done()
					wall := time.Since(start)
					cpu = cpu851() - cpu
					runtime.ReadMemStats(&z)
					if e != nil || !bytes.Equal(got, blob) {
						t.Fatal("exact native envelope bytes", e)
					}
					t.Logf("envelope851 timing family=%d rep=%d mode=%d pieces=%d bytes=%d alloc=%d cpu=%s wall=%s", i, rep, mode, len(r.Pieces), len(got), z.TotalAlloc-a.TotalAlloc, cpu, wall)
				}
			}
			owned, e := s.authRecordBlob(r)
			if e != nil || len(owned) == 0 {
				t.Fatal(e)
			}
			owned[0] ^= 1
			second, e := s.authRecordBlob(r)
			if e != nil || !bytes.Equal(second, blob) {
				t.Fatal("independent returned envelope", e)
			}
			g, e := s.rgBuild(context.Background(), (OptimizePolicy{AuthPolicy: AuthPolicy{Order: "oldest", MaxDepth: 2, MaxBases: 1, AllowDelta: true}, Profile: "archive", Algorithm: "current", Locality: []int{0}}).norm())
			if e != nil {
				t.Fatal("native current optimizer graph", e)
			}
			if _, ok := g.idx[shaB]; !ok {
				t.Fatal("native optimizer target absent")
			}
			g.close()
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
