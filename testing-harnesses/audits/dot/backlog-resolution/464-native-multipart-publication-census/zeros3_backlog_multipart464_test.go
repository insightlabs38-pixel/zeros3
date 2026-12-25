package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type mp464Stats struct {
	units, seq, gen uint64
	off             int64
	writes, syscw   uint64
}

func mp464IO(t *testing.T) map[string]uint64 {
	t.Helper()
	raw, e := os.ReadFile("/proc/self/io")
	if e != nil {
		t.Fatal(e)
	}
	out := map[string]uint64{}
	for _, l := range strings.Split(string(raw), "\n") {
		k, v, ok := strings.Cut(l, ":")
		if !ok {
			continue
		}
		n, e := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
		if e != nil {
			t.Fatal(e)
		}
		out[k] = n
	}
	return out
}
func mp464Snapshot(t *testing.T, s *Store) mp464Stats {
	t.Helper()
	if s.journal.wm == nil {
		t.Fatal("watermark absent")
	}
	io := mp464IO(t)
	w := s.journal.wm.last
	return mp464Stats{uint64(s.txnUnits.Load()), w.Seq, w.Gen, s.journal.writeOffset, io["write_bytes"], io["syscw"]}
}
func mp464Delta(t *testing.T, stage string, a, b mp464Stats, elapsed time.Duration) {
	t.Helper()
	t.Logf("stage=%s unit_delta=%d frame_delta=%d group_delta=%d append_bytes=%d process_write_bytes=%d process_syscw=%d elapsed=%s", stage, b.units-a.units, b.seq-a.seq, b.gen-a.gen, b.off-a.off, b.writes-a.writes, b.syscw-a.syscw, elapsed)
}
func mp464Part(s *Store, key, id string, n int, b []byte) (string, error) {
	done := s.beginOp()
	defer done()
	tap := s.startMultipartHash("b", key, id, n)
	ing, e := s.ingestStream(tap.wrap(bytes.NewReader(b)), true, ingestOptions{size: int64(len(b)), noObject: tap == nil})
	if e != nil {
		return "", e
	}
	tap.finish(&ing)
	return s.commitPart("b", key, id, n, ing)
}
func TestBacklogMultipart464(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	src, e := os.ReadFile(filepath.Join(root, "exe71/f6020da0439d4ae0cfb017bd66b943afba88cefd/zeros3"))
	if e != nil || len(src) < 12<<20 {
		t.Fatal(e, len(src))
	}
	for _, mode := range []string{"lazy", "sync"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_WATERMARK", mode)
			for _, arm := range []string{"put", "one-part", "three-parts"} {
				t.Run(arm, func(t *testing.T) {
					dir := journal449Dir(t)
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer func() { s.Close() }()
					if e = s.CreateBucket("b"); e != nil {
						t.Fatal(e)
					}
					if !s.txnOn() {
						t.Fatal("expected native txn object publication")
					}
					expected := map[string][]byte{}
					if arm == "put" {
						a := mp464Snapshot(t, s)
						at := time.Now()
						for i := 0; i < 4; i++ {
							b := src[i*(1<<20) : (i+1)*(1<<20)]
							key := fmt.Sprintf("v/%d", i)
							done := s.beginOp()
							ing, e := s.ingestStream(bytes.NewReader(b), true, ingestOptions{size: int64(len(b)), overlapFlush: true})
							if e == nil {
								_, e = s.commitIngested("b", key, ing, "application/octet-stream", nil, putCondition{})
							}
							done()
							if e != nil {
								t.Fatal(e)
							}
							expected[key] = b
						}
						mp464Delta(t, "put", a, mp464Snapshot(t, s), time.Since(at))
					} else {
						groups := 4
						if arm == "three-parts" {
							groups = 1
						}
						for j := 0; j < groups; j++ {
							key := fmt.Sprintf("v/%d", j)
							a := mp464Snapshot(t, s)
							at := time.Now()
							id, e := s.CreateMultipartUpload("b", key, "application/octet-stream", nil)
							if e != nil {
								t.Fatal(e)
							}
							mp464Delta(t, "create", a, mp464Snapshot(t, s), time.Since(at))
							var parts [][]byte
							if arm == "one-part" {
								parts = [][]byte{src[j*(1<<20) : (j+1)*(1<<20)]}
							} else {
								parts = [][]byte{src[:5<<20], src[5<<20 : 10<<20], src[10<<20 : 11<<20]}
							}
							var tags []completedPart
							var full []byte
							a = mp464Snapshot(t, s)
							at = time.Now()
							for i, b := range parts {
								tag, e := mp464Part(s, key, id, i+1, b)
								if e != nil {
									t.Fatal(e)
								}
								tags = append(tags, completedPart{PartNumber: i + 1, ETag: tag})
								full = append(full, b...)
							}
							mp464Delta(t, "parts", a, mp464Snapshot(t, s), time.Since(at))
							got, e := s.ListParts("b", key, id)
							if e != nil || len(got) != len(parts) {
								t.Fatal("parts", e, len(got))
							}
							a = mp464Snapshot(t, s)
							at = time.Now()
							if _, _, e = s.CompleteMultipartUpload("b", key, id, tags); e != nil {
								t.Fatal(e)
							}
							mp464Delta(t, "complete", a, mp464Snapshot(t, s), time.Since(at))
							expected[key] = full
						}
					}
					for k, b := range expected {
						o441Check(t, s, k, b)
					}
					o441Deep(t, s)
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					s, e = OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					for k, b := range expected {
						o441Check(t, s, k, b)
					}
					o441Deep(t, s)
				})
			}
		})
	}
}
