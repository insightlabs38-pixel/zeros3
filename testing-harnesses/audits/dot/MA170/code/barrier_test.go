package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestMA170RegressMA169PartBoundaryOrder(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for rep := range 6 {
		t.Run(fmt.Sprint(rep), func(t *testing.T) {
			root := t.TempDir()
			s, e := OpenStore(root)
			if e != nil {
				t.Fatal(e)
			}
			if err := s.enablePartBatch169(); err != nil {
				t.Fatal(err)
			}
			s.releaseSlice170 = 2
			const bucket = "boundary"
			if e = s.CreateBucket(bucket); e != nil {
				t.Fatal(e)
			}
			one := make([]byte, 6<<20)
			_, _ = rand.New(rand.NewSource(145773)).Read(one)
			seed, e := s.CreateMultipartUpload(bucket, "seed", "text/plain", nil)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.UploadPart(bucket, "seed", seed, 1, one); e != nil {
				t.Fatal(e)
			}
			seedRow, e := s.ListParts(bucket, "seed", seed)
			if e != nil {
				t.Fatal(e)
			}
			r := seedRow[0]
			ing := ingestResult{chunks: r.chunks, size: r.size}
			idBytes, e := hex.DecodeString(r.etag)
			if e != nil {
				t.Fatal(e)
			}
			copy(ing.etagMD5[:], idBytes)
			id, e := s.CreateMultipartUpload(bucket, "target", "text/plain", nil)
			if e != nil {
				t.Fatal(e)
			}
			// Establish a live upload and then race independent part requests with
			// a normal terminal operation. No invalid frames or external target.
			if _, e = s.commitPart(bucket, "target", id, 1, ing); e != nil {
				t.Fatal(e)
			}
			const writers = 24
			errs := make([]error, writers)
			var wg sync.WaitGroup
			var stop sync.Once
			start := make(chan struct{})
			abort := make(chan struct{})
			for w := range writers {
				wg.Go(func() {
					<-start
					if w == writers/2 {
						defer stop.Do(func() { close(abort) })
					}
					for i := 0; i < 4; i++ {
						if w == writers/2 && i == 1 {
							stop.Do(func() { close(abort) })
						}
						_, e := s.commitPart(bucket, "target", id, 1+w*4+i, ing)
						if e != nil && !errors.Is(e, errNoSuchUpload) {
							errs[w] = e
							return
						}
					}
				})
			}
			var ae error
			wg.Go(func() { <-abort; ae = s.AbortMultipartUpload(bucket, "target", id) })
			close(start)
			wg.Wait()
			if ae != nil {
				t.Fatal(ae)
			}
			for _, e := range errs {
				if e != nil {
					t.Fatal(e)
				}
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			b, e := os.ReadFile(filepath.Join(root, "journal", "visibility.log"))
			if e != nil {
				t.Fatal(e)
			}
			_, pos, e := journalGroupHeader(bytes.NewReader(b))
			if e != nil {
				t.Fatal(e)
			}
			partCount, abortCount, actualGroups, eligible, run := 0, 0, 0, 0, 0
			sawAbort := false
			for pos.end < int64(len(b)) {
				sz, n, ok := journalGroupGeometry(b[pos.end:], pos)
				if !ok {
					t.Fatal("native group geometry")
				}
				group := b[pos.end : pos.end+int64(sz)]
				next, ok := journalCheckGroup(group, pos, n)
				if !ok {
					t.Fatal("native group proof")
				}
				matched := 0
				if !journalGroupFrames(group[journalGroupBegin:sz-journalGroupFooter], pos.sequence+1, n, func(r journalRecord) {
					if r.recType == recordTypeUploadPart {
						var p journalUploadPartPayload
						if e := json.Unmarshal(r.payload, &p); e != nil {
							t.Fatal(e)
						}
						if p.UploadID == id {
							if sawAbort {
								t.Fatal("authenticated replay has upload after terminal event")
							}
							matched++
							partCount++
							run++
							return
						}
					}
					if run > 0 {
						eligible += (run + 7) / 8
						run = 0
					}
					if r.recType == recordTypeAbortMultipartUpload {
						var p journalAbortMultipartPayload
						if e := json.Unmarshal(r.payload, &p); e != nil {
							t.Fatal(e)
						}
						if p.UploadID == id {
							sawAbort = true
							abortCount++
						}
					}
				}) {
					t.Fatal("native frame proof")
				}
				if matched > 0 {
					if matched != n || n > partBatchRows169 || sz > partBatchBytes169 {
						t.Fatal("part group crossed a fence or bound", matched, n, sz)
					}
					actualGroups++
				}
				pos = next
			}
			if run > 0 {
				eligible += (run + 7) / 8
			}
			if abortCount != 1 || partCount < 1 {
				t.Fatal("expected ordinary terminal history")
			}
			v, e := OpenStoreShared(root)
			if e != nil {
				t.Fatal(e)
			}
			defer v.Close()
			if _, e = v.ListParts(bucket, "target", id); !errors.Is(e, errNoSuchUpload) {
				t.Fatal("terminal mutation did not replay", e)
			}
			fmt.Printf("MA169BARRIER %d %d %d %d %d\n", rep, partCount, actualGroups, eligible, abortCount)
		})
	}
}
