package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// Reference for complete healthy native journals only. All actual group
// validation is delegated to the incumbent, unmodified validator.
func journalBuffered966(f io.ReaderAt, end int64) (journalScan, journalGroupPos, int64, error) {
	pos, err := journalGroupStart(f, 0, 0)
	sc := journalScan{Size: end, LastStart: -1}
	if err != nil {
		return sc, pos, 0, err
	}
	r := newSectionReader(f, pos.end, end-pos.end, journalReadBuffer)
	var scratch []byte
	var reused int64
	for pos.end < end {
		h, err := r.Peek(journalGroupBegin)
		if err != nil {
			return sc, pos, reused, err
		}
		size, count, ok := journalGroupGeometry(h, pos)
		if !ok || int64(size) > end-pos.end {
			return sc, pos, reused, fmt.Errorf("unexpected reference geometry")
		}
		var group []byte
		borrowed := size <= r.Buffered()
		if borrowed {
			group, err = r.Peek(size)
			if err != nil {
				return sc, pos, reused, err
			}
			reused += int64(size)
		} else {
			if cap(scratch) < size {
				scratch = make([]byte, size)
			}
			group = scratch[:size]
			if _, err = io.ReadFull(r, group); err != nil {
				return sc, pos, reused, err
			}
		}
		next, ok := journalCheckGroup(group, pos, count)
		if !ok {
			return sc, pos, reused, fmt.Errorf("unexpected reference validation result")
		}
		if borrowed {
			if _, err = r.Discard(size); err != nil {
				return sc, pos, reused, err
			}
		}
		sc.Frames += count
		sc.LastStart = pos.end
		pos = next
	}
	sc.ValidEnd, sc.LastSeq = pos.end, pos.sequence
	return sc, pos, reused, nil
}
func TestBacklogJournalBuf966(t *testing.T) {
	for _, mode := range []string{"small", "medium", "wide", "mixed"} {
		t.Run(mode, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "visibility.log")
			id := newUUIDv7()
			if e := os.WriteFile(path, journalGroupFileHeader(id), 0644); e != nil {
				t.Fatal(e)
			}
			j, ae, e := openJournalOpts(path, journalOpenOpts{grouped: true, storeID: id})
			if e != nil || ae != nil {
				t.Fatalf("open writer %v %v", e, ae)
			}
			total := 0
			for g := 0; g < 24; g++ {
				n := 128
				switch mode {
				case "medium":
					n = 512
				case "wide":
					n = 2048
				case "mixed":
					n = []int{64, 512, 2048, 32}[g%4]
				}
				recs := make([]journalFrameIn, 0, n)
				for i := range n {
					u := newUUIDv7()
					key := fmt.Sprintf("object/%05d/%05d", g, i)
					p, e := json.Marshal(journalPutPayload{Bucket: "bench", Key: key, ManifestUUID: u, ManifestSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(key))), Size: 64 << 10, ETag: "0123456789abcdef0123456789abcdef", ContentType: "application/octet-stream", VersionID: u})
					if e != nil {
						t.Fatal(e)
					}
					recs = append(recs, journalFrameIn{recType: recordTypePutObjectRoot, payload: p})
					total++
				}
				if _, e = j.appendFrames(recs); e != nil {
					t.Fatal(e)
				}
			}
			if e = j.close(); e != nil {
				t.Fatal(e)
			}
			f, e := os.Open(path)
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			st, e := f.Stat()
			if e != nil {
				t.Fatal(e)
			}
			want, pos, ae, e := scanJournalGroups(f, 0, st.Size(), 0, false, nil)
			if e != nil || ae != nil || want.Damage != nil || want.Frames != total || want.ValidEnd != st.Size() {
				t.Fatalf("stock replay %v %v %+v", e, ae, want)
			}
			for trial := 0; trial < 8; trial++ {
				for k := 0; k < 2; k++ {
					alt := (trial+k)%2 == 1
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					at := time.Now()
					var sc journalScan
					var p journalGroupPos
					var e, ae error
					var reused int64
					if alt {
						sc, p, reused, e = journalBuffered966(f, st.Size())
					} else {
						sc, p, ae, e = scanJournalGroups(f, 0, st.Size(), 0, false, nil)
					}
					elapsed := time.Since(at)
					runtime.ReadMemStats(&b)
					if e != nil || ae != nil || sc != want || p != pos {
						t.Fatalf("replay not equal: %v %v %+v %+v", e, ae, sc, p)
					}
					t.Logf("mode=%s trial=%d alternate=%t records=%d file=%d borrowed=%d alloc=%d wall=%s", mode, trial, alt, total, st.Size(), reused, b.TotalAlloc-a.TotalAlloc, elapsed)
				}
			}
		})
	}
}
