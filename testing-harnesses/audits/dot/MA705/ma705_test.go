package main

import (
	"encoding/xml"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

func TestMA705SignedReserveRetry(t *testing.T) {
	patched := os.Getenv("MA705_PATCH") == "1"
	for _, stage := range []bool{false, true} {
		for _, multi := range []bool{false, true} {
			t.Run(fmt.Sprintf("staged=%v/batch=%v", stage, multi), func(t *testing.T) {
				root := t.TempDir()
				s, e := OpenStore(root)
				mustOK(t, e)
				defer func() {
					if s != nil {
						_ = s.Close()
					}
				}()
				mustOK(t, s.CreateBucket("b"))
				put := func(k, v string) { _, e := s.PutObject("b", k, []byte(v), "", nil); mustOK(t, e) }
				put("keep", "unrelated exact bytes")
				n := 1
				if multi {
					n = 3
				}
				for i := range n {
					put(fmt.Sprintf("drop%d", i), "delete once")
				}
				p := filepath.Join(root, spaceBallastName)
				if stage {
					p += ".tmp"
				}
				f, e := os.Create(p)
				mustOK(t, e)
				_, e = f.Write(make([]byte, spaceBallastBytes))
				mustOK(t, e)
				mustOK(t, f.Sync())
				mustOK(t, f.Close())
				fi, e := os.Stat(p)
				mustOK(t, e)
				if fi.Sys().(*syscall.Stat_t).Blocks*512 != spaceBallastBytes {
					t.Fatal("fixture does not own the actual reserve")
				}
				srv, signer := newTestServerAndSignerFor(t, s)
				var fail, write atomic.Int64
				defer func() { testJournalFault = nil }()
				testJournalFault = func(op string, n int) (int, error) {
					if op == faultJournalWrite {
						write.Add(1)
						if _, e := os.Stat(p); e == nil {
							fail.Add(1)
							return n / 3, syscall.ENOSPC
						}
					}
					return 0, nil
				}
				m, path, body := "DELETE", "/b/drop0", []byte(nil)
				if multi {
					m, path, body = "POST", "/b?delete", []byte("<Delete><Object><Key>drop0</Key></Object><Object><Key>drop1</Key></Object><Object><Key>drop2</Key></Object></Delete>")
				}
				req, rawPath, query := mustAuthTestRequest(m, path, body)
				signTestRequest(t, req, signer, rawPath, query, body, time.Now(), nil)
				rec := httptest.NewRecorder()
				srv.ServeHTTP(rec, req)
				testJournalFault = nil
				recovered := patched || !stage
				if multi {
					var res struct {
						Deleted []struct{ Key string }
						Error   []struct{ Key, Code string }
					}
					mustOK(t, xml.Unmarshal(rec.Body.Bytes(), &res))
					if rec.Code != 200 || recovered && (len(res.Deleted) != n || len(res.Error) != 0) || !recovered && (len(res.Deleted) != 0 || len(res.Error) != n) {
						t.Fatalf("batch status=%d XML=%s", rec.Code, rec.Body.String())
					}
				} else {
					want := 507
					if recovered {
						want = 204
					}
					if rec.Code != want {
						t.Fatalf("status=%d want=%d XML=%s", rec.Code, want, rec.Body.String())
					}
				}
				if fail.Load() != 1 || recovered && write.Load() != 2 || !recovered && write.Load() != 1 {
					t.Fatalf("failures=%d attempts=%d", fail.Load(), write.Load())
				}
				if _, e = os.Stat(p); os.IsNotExist(e) != recovered {
					t.Fatalf("reserve status %v", e)
				}
				mustOK(t, s.Close())
				s = nil
				fresh, e := OpenStore(root)
				mustOK(t, e)
				defer fresh.Close()
				_, got, e := fresh.GetObject("b", "keep")
				mustOK(t, e)
				if string(got) != "unrelated exact bytes" {
					t.Fatal("unrelated content changed")
				}
				for i := range n {
					_, got, e := fresh.GetObject("b", fmt.Sprintf("drop%d", i))
					if recovered && !errors.Is(e, errNoSuchKey) || !recovered && (e != nil || string(got) != "delete once") {
						t.Fatalf("reopen object %d err=%v bytes=%q", i, e, got)
					}
				}
				verify, e := fresh.Verify(true)
				mustOK(t, e)
				if !verify.OK() {
					t.Fatal(verify.Issues)
				}
				t.Logf("staged=%t batch=%t recovered=%t true_blocks=%d fault_attempts=%d journal_attempts=%d status=%d reopen_exact=true", stage, multi, recovered, fi.Sys().(*syscall.Stat_t).Blocks*512, fail.Load(), write.Load(), rec.Code)
			})
		}
	}
}
