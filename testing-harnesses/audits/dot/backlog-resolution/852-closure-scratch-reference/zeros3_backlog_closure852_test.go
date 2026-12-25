package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
)

func cpu852() time.Duration {
	var r syscall.Rusage
	if e := syscall.Getrusage(syscall.RUSAGE_SELF, &r); e != nil {
		panic(e)
	}
	return time.Duration(r.Utime.Nano() + r.Stime.Nano())
}
func (wire authClosureWire) writeScratch852(s *Store, w io.Writer) error {
	h := sha256.New()
	mw := io.MultiWriter(w, h)
	put := func(b []byte) error { _, err := mw.Write(b); return err }
	var encodedLength [binary.MaxVarintLen64]byte
	putLength := func(n int) error { return put(encodedLength[:binary.PutUvarint(encodedLength[:], uint64(n))]) }
	if err := put([]byte(authXferMagic)); err != nil {
		return err
	}
	if err := putLength(len(wire.records)); err != nil {
		return err
	}
	for _, r := range wire.records {
		rb, err := r.marshal()
		if err != nil {
			return err
		}
		if err := putLength(len(rb)); err != nil {
			return err
		}
		if err := put(rb); err != nil {
			return err
		}
	}
	if err := putLength(len(wire.chunks)); err != nil {
		return err
	}
	hnd := &packHandles{scratch: true}
	defer hnd.close()
	for _, c := range wire.chunks {
		sum, _ := decodeHexSHA256(c.SHA256) // validated during planning
		data, err := s.casReadH(sum, nil, hnd)
		if err != nil {
			data, err = s.casRead(sum)
		}
		if err != nil {
			return fmt.Errorf("export closure: component %s: %w", c.SHA256[:12], err)
		}
		if int64(len(data)) != c.Length {
			return fmt.Errorf("export closure: component %s: %w", c.SHA256[:12], errAuthMismatch)
		}
		if err := put(sum[:]); err != nil {
			return err
		}
		if err := putLength(len(data)); err != nil {
			return err
		}
		if err := put(data); err != nil {
			return err
		}
	}
	_, err := w.Write(h.Sum(nil))
	return err
}

func TestBacklogClosure852(t *testing.T) {
	work := os.Getenv("ZEROS3_BACKLOG_852_ROOT")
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

			var baseWire bytes.Buffer
			if e = s.ExportAuthorityClosure(shaA, &baseWire); e != nil {
				t.Fatal(e)
			}
			for _, thin := range []bool{false, true} {
				var destHas func([32]byte) bool
				if thin {
					destHas = func(x [32]byte) bool { return x == shaA }
				}
				recs, e := s.authClosureOrder(shaB, destHas)
				if e != nil {
					t.Fatal(e)
				}
				wire, e := s.planAuthorityClosure(recs, nil)
				if e != nil {
					t.Fatal(e)
				}
				var original, alternative bytes.Buffer
				if e = wire.write(s, &original); e != nil {
					t.Fatal(e)
				}
				if e = wire.writeScratch852(s, &alternative); e != nil || !bytes.Equal(original.Bytes(), alternative.Bytes()) || int64(original.Len()) != wire.size {
					t.Fatal("canonical whole closure", e)
				}
				packSt := s.packSnap()
				packed := 0
				packs := map[int32]bool{}
				for _, c := range wire.chunks {
					sum, e := decodeHexSHA256(c.SHA256)
					if e != nil {
						t.Fatal(e)
					}
					if l, ok := packSt.lookup(sum); ok {
						packed++
						packs[l.pack] = true
					}
				}
				t.Logf("closure852 family=%d thin=%t records=%d chunks=%d packed=%d packs=%d bytes=%d", i, thin, len(wire.records), len(wire.chunks), packed, len(packs), original.Len())
				for rep := 0; rep < 6; rep++ {
					for j := 0; j < 2; j++ {
						mode := (rep + j) % 2
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						start := time.Now()
						cpu := cpu852()
						digest := sha256.New()
						if mode == 0 {
							e = wire.write(s, digest)
						} else {
							e = wire.writeScratch852(s, digest)
						}
						wall := time.Since(start)
						cpu = cpu852() - cpu
						runtime.ReadMemStats(&b)
						if e != nil || [32]byte(digest.Sum(nil)) != sha256.Sum256(original.Bytes()) {
							t.Fatal("entire exact encoded closure hash", e)
						}
						t.Logf("closure852 timing family=%d thin=%t rep=%d mode=%d bytes=%d alloc=%d cpu=%s wall=%s", i, thin, rep, mode, original.Len(), b.TotalAlloc-a.TotalAlloc, cpu, wall)
					}
				}
				for mode, buf := range [][]byte{original.Bytes(), alternative.Bytes()} {
					q, e := OpenStore(filepath.Join(dir, fmt.Sprintf("receiver-%t-%d", thin, mode)))
					if e != nil {
						t.Fatal(e)
					}
					if thin {
						if e = q.ImportAuthorityClosure(bytes.NewReader(baseWire.Bytes())); e != nil {
							t.Fatal("actual known base", e)
						}
					}
					if e = q.ImportAuthorityClosure(bytes.NewReader(buf)); e != nil {
						t.Fatal("native unchanged closure import", e)
					}
					rr, e := q.authLoad(shaB)
					if e != nil || rr == nil {
						t.Fatal(e)
					}
					if _, _, e = q.authProve(rr, 2); e != nil {
						t.Fatal("full native imported proof", e)
					}
					if e = q.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					for j, data := range [][]byte{a, b} {
						done := q.beginOp()
						ing, e := q.ingestStream(bytes.NewReader(data), true, ingestOptions{size: int64(len(data)), overlapFlush: true})
						if e == nil {
							_, e = q.commitIngested("b", fmt.Sprint(j), ing, "application/octet-stream", nil, putCondition{})
						}
						done()
						if e != nil {
							t.Fatal(e)
						}
					}
					rdDir := q.root
					if e = q.Close(); e != nil {
						t.Fatal(e)
					}
					q, e = OpenStore(rdDir)
					if e != nil {
						t.Fatal(e)
					}
					for j, data := range [][]byte{a, b} {
						ent, m, e := q.headServed("b", fmt.Sprint(j))
						if e != nil || ent.size != int64(len(data)) {
							t.Fatal(e)
						}
						got, e := q.readServedRange(m, 0, ent.size)
						if e != nil || !bytes.Equal(got, data) {
							t.Fatal("full native reopened body", e)
						}
					}
					if v, e := q.Verify(true); e != nil || !v.OK() {
						t.Fatal(e, v.Issues)
					}
					if e = q.Close(); e != nil {
						t.Fatal(e)
					}
					if e = os.RemoveAll(rdDir); e != nil {
						t.Fatal(e)
					}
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
