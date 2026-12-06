package main

import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestMA170OrderedNotification(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	for _, opt := range []struct {
		mode            uint8
		compound, crash bool
	}{
		{0, false, false}, {1, false, false}, {2, false, false}, {2, true, false}, {2, false, true},
	} {
		t.Run(fmt.Sprintf("mode%d-compound%t-panic%t", opt.mode, opt.compound, opt.crash), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.enablePartBatch169(); e != nil {
				t.Fatal(e)
			}
			s.releaseSlice170 = opt.mode
			const bucket = "ordering"
			if e = s.CreateBucket(bucket); e != nil {
				t.Fatal(e)
			}
			id, e := s.CreateMultipartUpload(bucket, "part", "text/plain", nil)
			if e != nil {
				t.Fatal(e)
			}
			abortID, e := s.CreateMultipartUpload(bucket, "terminal", "text/plain", nil)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = s.UploadPart(bucket, "part", id, 1, []byte("authentic recipe")); e != nil {
				t.Fatal(e)
			}
			src, e := s.ListParts(bucket, "part", id)
			if e != nil || len(src) != 1 {
				t.Fatal(e, len(src))
			}
			req := func(k int) *rootCommitReq {
				p := *src[0]
				p.partNumber = k
				b, e := encodeUploadPartPayload(journalUploadPartPayload{UploadID: id, ETag: p.etag, PartNumber: k, Size: p.size, Chunks: p.chunks, UploadedAt: p.uploadedAt})
				if e != nil {
					t.Fatal(e)
				}
				return &rootCommitReq{part169: &partCommit169{bucket: bucket, key: "part", upload: id, part: &p, payload: b}}
			}
			ready, begin := make(chan struct{}), make(chan struct{})
			fence, continueFence := make(chan struct{}), make(chan struct{})
			var beginOnce, endOnce sync.Once
			var wg sync.WaitGroup
			finish := func() { beginOnce.Do(func() { close(begin) }); endOnce.Do(func() { close(continueFence) }); wg.Wait() }
			defer finish()
			wg.Go(func() {
				_ = s.submitSerialMutation(func() error { close(ready); <-begin; return nil })
			})
			select {
			case <-ready:
			case <-time.After(2 * time.Second):
				t.Fatal("setup gate not entered")
			}
			leader, follower, last := req(2), req(3), req(4)
			terminal := &rootCommitReq{serial: func() error {
				close(fence)
				<-continueFence
				if opt.crash {
					panic("injected independent queue fence panic")
				}
				return s.abortMultipartUpload(bucket, "terminal", abortID)
			}}
			type pending struct {
				items  []*rootCommitReq
				done   chan struct{}
				caught any
			}
			enqueue := func(size int, items ...*rootCommitReq) *pending {
				p := &pending{items: items, done: make(chan struct{})}
				wg.Go(func() {
					defer close(p.done)
					defer func() { p.caught = recover() }()
					s.submitRootCommits(p.items)
				})
				deadline := time.Now().Add(2 * time.Second)
				for {
					s.commits.mu.Lock()
					n := len(s.commits.q)
					s.commits.mu.Unlock()
					if n == size {
						return p
					}
					if time.Now().After(deadline) {
						t.Fatalf("queue length=%d want=%d", n, size)
					}
					runtime.Gosched()
				}
			}
			a := enqueue(1, leader)
			var b *pending
			expectedRows := 3
			queueSize := 2
			if opt.compound {
				spare := req(5)
				b = enqueue(3, follower, spare)
				expectedRows++
				queueSize++
			} else {
				b = enqueue(2, follower)
			}
			c := enqueue(queueSize+1, terminal)
			z := enqueue(queueSize+2, last)
			beginOnce.Do(func() { close(begin) })
			select {
			case <-fence:
			case <-time.After(2 * time.Second):
				t.Fatal("target fence not entered")
			}
			active, e := s.ListParts(bucket, "part", id)
			if e != nil || len(active) != expectedRows {
				t.Fatal(e, len(active))
			}
			shouldRelease := opt.mode != 0 && !opt.compound
			if shouldRelease {
				select {
				case <-b.done:
				case <-time.After(2 * time.Second):
					t.Fatal("durable follower is still waiting")
				}
				if b.caught != nil || follower.err != nil || !follower.notified170 {
					t.Fatal(b.caught, follower.err)
				}
			} else {
				select {
				case <-b.done:
					t.Fatal("baseline or compound caller returned at the fence")
				default:
				}
			}
			for _, p := range []*pending{a, c, z} {
				select {
				case <-p.done:
					t.Fatal("driver, terminal or later request released prematurely")
				default:
				}
			}
			finish()
			if opt.crash {
				if a.caught == nil || follower.err != nil || terminal.err == nil || last.err == nil {
					t.Fatal("panic did not preserve released result and fail each unresolved request", a.caught, follower.err, terminal.err, last.err)
				}
				if _, e = s.UploadPart(bucket, "part", id, 6, []byte("not acknowledged")); e == nil || !strings.Contains(e.Error(), "poisoned") {
					t.Fatal(e)
				}
			} else {
				for _, p := range []*pending{a, b, c, z} {
					for _, r := range p.items {
						if r.err != nil {
							t.Fatal(r.err)
						}
					}
				}
				expectedRows++
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			read, e := OpenStoreShared(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer read.Close()
			if rows, e := read.ListParts(bucket, "part", id); e != nil || len(rows) != expectedRows {
				t.Fatal(e, len(rows))
			}
			_, e = read.ListParts(bucket, "terminal", abortID)
			if opt.crash && e != nil || !opt.crash && !errors.Is(e, errNoSuchUpload) {
				t.Fatal("terminal replay", e)
			}
			fmt.Printf("MA170FENCE mode=%d early=%t compound=%t later_panic=%t reopened_rows=%d\n", opt.mode, shouldRelease, opt.compound, opt.crash, expectedRows)
		})
	}
}
