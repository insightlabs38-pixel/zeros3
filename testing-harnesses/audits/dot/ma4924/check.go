package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
)

func ma4924CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}

func TestMA4924SignedDeleteChannels(t *testing.T) {
	for _, n := range []int{1, 128, 768} {
		t.Run(fmt.Sprint(n), func(t *testing.T) { ma4924Delete(t, n) })
	}
}
func ma4924Delete(t *testing.T, n int) {
	srv, _, cfg, closePlain := newSnapshotTestServer(t, "b")
	defer closePlain()
	h := httptest.NewUnstartedServer(srv)
	h.EnableHTTP2 = true
	h.StartTLS()
	defer h.Close()
	cfg.Endpoint, cfg.HTTPClient, cfg.Bucket = h.URL, h.Client(), "b"
	s := srv.store
	defer rootSignalsMA4924.Store(0)
	keys := make([]string, n)
	var xmlBody strings.Builder
	xmlBody.WriteString("<Delete>")
	for i := range keys {
		keys[i] = fmt.Sprintf("target/%04d", i)
		fmt.Fprintf(&xmlBody, "<Object><Key>%s</Key></Object>", keys[i])
	}
	xmlBody.WriteString("</Delete>")
	req := []byte(xmlBody.String())
	payload := []byte("real-published-short-body for bulk delete")
	putAll := func() {
		for _, k := range keys {
			func() {
				defer s.beginOp()()
				in, e := s.ingestStream(bytes.NewReader(payload), true, ingestOptions{size: int64(len(payload)), overlapFlush: true})
				mustOK(t, e)
				_, e = s.commitIngested("b", k, in, "application/octet-stream", nil, putCondition{})
				mustOK(t, e)
			}()
		}
	}
	var want []byte
	for r := -1; r < 4; r++ {
		for i := 0; i < 4; i++ {
			arm := (r + i + 4) % 4
			rootSignalsMA4924.Store(0)
			putAll()
			mode := int64(arm)
			if arm == 3 {
				mode = 0
			}
			rootSignalsMA4924.Store(mode)
			runtime.GC()
			var a, b runtime.MemStats
			runtime.ReadMemStats(&a)
			startCnt := rootSignalChannelsMA4924.Load()
			cpu, start := ma4924CPU(t), time.Now()
			resp, raw, e := cfg.signAndDo(t.Context(), http.MethodPost, "/b?delete", req, nil)
			wall := time.Since(start).Nanoseconds()
			cpu = ma4924CPU(t) - cpu
			runtime.ReadMemStats(&b)
			mustOK(t, e)
			diff := rootSignalChannelsMA4924.Load() - startCnt
			expected := []int64{int64(n + 1), 2, 0}[mode]
			if resp.ProtoMajor != 2 || resp.StatusCode != 200 || diff != expected {
				t.Fatalf("incorrect signed response or wait count: status=%d arm=%d got=%d expected=%d", resp.StatusCode, arm, diff, expected)
			}
			var result deleteResultXML
			mustOK(t, xml.Unmarshal(raw, &result))
			if len(result.Deleted) != n || len(result.Errors) != 0 {
				t.Fatal("did not commit every deleted key")
			}
			if want != nil && !bytes.Equal(want, raw) {
				t.Fatal("signed XML changes")
			}
			want = raw
			for _, k := range []string{keys[0], keys[n-1]} {
				if e, err := s.objFind("b", k); err != nil || e != nil {
					t.Fatal("visibility before result")
				}
			}
			if r >= 0 {
				t.Logf("MA4924 n=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d channels=%d", n, r, arm, b.TotalAlloc-a.TotalAlloc, cpu, wall, diff)
			}
		}
	}
}

func TestMA4924WaitForWholeQueuedSubmissions(t *testing.T) {
	s, e := OpenStore(t.TempDir())
	mustOK(t, e)
	defer s.Close()
	for arm := int64(0); arm <= 2; arm++ {
		rootSignalsMA4924.Store(arm)
		defer rootSignalsMA4924.Store(0)
		started, release, leadDone := make(chan struct{}), make(chan struct{}), make(chan struct{})
		go func() {
			s.submitSerialMutation(func() error { close(started); <-release; return nil })
			close(leadDone)
		}()
		<-started
		done := make(chan []*rootCommitReq, 2)
		for _, n := range []int{3, 32} {
			batch := make([]*rootCommitReq, n)
			for i := range batch {
				// Each result is overwritten by the queue worker, before
				// the submitter is released. This is a separate scheduling
				// test, not a journal instrumentation substitute.
				batch[i] = &rootCommitReq{serial: func() error { return fmt.Errorf("applied-%d", i) }}
			}
			go func(group []*rootCommitReq) { s.submitRootCommits(group); done <- group }(batch)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			s.commits.mu.Lock()
			queued := len(s.commits.q)
			s.commits.mu.Unlock()
			if queued == 35 {
				break
			}
			if time.Now().After(deadline) {
				close(release)
				t.Fatalf("followers not queued: %d", queued)
			}
			runtime.Gosched()
		}
		select {
		case <-done:
			close(release)
			t.Fatal("premature completion")
		default:
		}
		close(release)
		<-leadDone
		for range 2 {
			select {
			case group := <-done:
				for i, r := range group {
					if r.err == nil || r.err.Error() != fmt.Sprintf("applied-%d", i) {
						t.Fatal("submission escaped before final result")
					}
					if i == 0 && (r.done == nil || r.lead == nil) {
						t.Fatal("queued submission lost signals")
					}
				}
			case <-time.After(5 * time.Second):
				t.Fatal("queued waiters were not released")
			}
		}
	}
}
