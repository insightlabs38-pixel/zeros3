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

func ma4928CPU(t *testing.T) int64 {
	var r syscall.Rusage
	mustOK(t, syscall.Getrusage(syscall.RUSAGE_SELF, &r))
	return r.Utime.Nano() + r.Stime.Nano()
}
func TestMA4928J2ConcurrentSignedWaiters(t *testing.T) {
	t.Setenv("ZEROS3_JOURNAL_FORMAT", "j2")
	srv, dir, cfg, closePlain := newSnapshotTestServer(t, "b")
	defer closePlain()
	h := httptest.NewUnstartedServer(srv)
	h.EnableHTTP2 = true
	h.StartTLS()
	defer h.Close()
	cfg.Endpoint, cfg.HTTPClient, cfg.Bucket = h.URL, h.Client(), "b"
	s := srv.store
	if !s.txnOn() {
		mustOK(t, s.enableTxnPublication())
	}
	if !s.txnOn() {
		t.Fatal("probe never enabled native unit publication")
	}
	defer rootSignalsMA4924.Store(0)
	body := bytes.Repeat([]byte("independent-payload"), 109)
	type outcome struct {
		id            int
		status, proto int
		data          []byte
		e             error
	}
	for _, count := range []int{1, 96} {
		const clients = 4
		xmls := make([][]byte, clients)
		keys := make([][]string, clients)
		for i := range clients {
			var x strings.Builder
			x.WriteString("<Delete>")
			for j := range count {
				k := fmt.Sprintf("objects/g%d/%03d", i, j)
				fmt.Fprintf(&x, "<Object><Key>%s</Key></Object>", k)
				keys[i] = append(keys[i], k)
			}
			x.WriteString("</Delete>")
			xmls[i] = []byte(x.String())
		}
		baseline := make([][]byte, clients)
		for round := -1; round < 4; round++ {
			for a := range 4 {
				arm := (round + a + 4) % 4
				rootSignalsMA4924.Store(0)
				for _, group := range keys {
					for _, k := range group {
						func() {
							defer s.beginOp()()
							in, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body)), overlapFlush: true})
							mustOK(t, e)
							_, e = s.commitIngested("b", k, in, "application/octet-stream", nil, putCondition{})
							mustOK(t, e)
						}()
					}
				}
				mode := int64(arm)
				if arm == 3 {
					mode = 0
				}
				rootSignalsMA4924.Store(mode)
				runtime.GC()
				before := rootSignalChannelsMA4924.Load()
				units := s.txnUnits.Load()
				begin, done := make(chan struct{}), make(chan outcome, 2*clients)
				for i := range 2 * clients {
					go func() {
						<-begin
						method, path, payload := http.MethodPost, "/b?delete", []byte(nil)
						if i < clients {
							payload = xmls[i]
						} else {
							method, path, payload = http.MethodPut, fmt.Sprintf("/b/keep/%d", i), append(bytes.Clone(body), byte(round), byte(i))
						}
						res, data, e := cfg.signAndDo(t.Context(), method, path, payload, nil)
						x := outcome{id: i, data: data, e: e}
						if res != nil {
							x.status, x.proto = res.StatusCode, res.ProtoMajor
						}
						done <- x
					}()
				}
				var m0, m1 runtime.MemStats
				runtime.ReadMemStats(&m0)
				cpu0, at := ma4928CPU(t), time.Now()
				close(begin)
				var results [2 * clients]outcome
				for i := range results {
					results[i] = <-done
				}
				wall := time.Since(at).Nanoseconds()
				cpu := ma4928CPU(t) - cpu0
				runtime.ReadMemStats(&m1)
				for _, x := range results {
					mustOK(t, x.e)
					if x.status != 200 || x.proto != 2 {
						t.Fatalf("bad signed result %d status=%d proto=%d %q", x.id, x.status, x.proto, x.data)
					}
					if x.id < clients {
						var z deleteResultXML
						mustOK(t, xml.Unmarshal(x.data, &z))
						if len(z.Deleted) != count || len(z.Errors) != 0 {
							t.Fatal("signed delete did not apply every target")
						}
						id := x.id
						if baseline[id] != nil && !bytes.Equal(baseline[id], x.data) {
							t.Fatal("signed response changed across arms")
						}
						baseline[id] = x.data
						for _, k := range keys[id] {
							got, err := s.objFind("b", k)
							mustOK(t, err)
							if got != nil {
								t.Fatal("delete acknowledged before visibility")
							}
						}
					} else {
						want := append(bytes.Clone(body), byte(round), byte(x.id))
						got, data, err := cfg.signAndDo(t.Context(), http.MethodGet, fmt.Sprintf("/b/keep/%d", x.id), nil, nil)
						mustOK(t, err)
						if got.StatusCode != 200 || !bytes.Equal(data, want) {
							t.Fatal("unrelated signed put differs")
						}
					}
				}
				channels := rootSignalChannelsMA4924.Load() - before
				if s.txnUnits.Load() <= units {
					t.Fatal("no publication unit during signed burst")
				}
				if mode == 0 && channels != int64(clients*(count+3)) || mode == 1 && channels != 4*clients || mode == 2 && (channels < 0 || channels > 4*clients || channels%2 != 0) {
					t.Fatalf("wrong channel budget mode=%d count=%d channels=%d", mode, count, channels)
				}
				if round >= 0 {
					t.Logf("MA4928 n=%d r=%d arm=%d alloc=%d cpu_ns=%d ns=%d channels=%d units=%d", count, round, arm, m1.TotalAlloc-m0.TotalAlloc, cpu, wall, channels, s.txnUnits.Load()-units)
				}
			}
		}
	}
	check, e := OpenStoreSharedPrefix(dir)
	mustOK(t, e)
	defer check.Close()
	v, e := check.objFind("b", "keep/7")
	mustOK(t, e)
	dead, e := check.objFind("b", "objects/g0/000")
	mustOK(t, e)
	if v == nil || dead != nil {
		t.Fatal("read-only reopen disagrees with acknowledged objects")
	}
}
