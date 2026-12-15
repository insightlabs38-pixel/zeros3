package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func ma3528Fixture(t *testing.T, s *Store, now time.Time, n int) (map[string]string, *multipartExpiryRule) {
	t.Helper()
	mustOK(t, s.CreateBucket("b"))
	mustOK(t, s.CreateBucket("outside"))
	ids := map[string]string{}
	put := func(bucket, key string, at time.Time) {
		id, e := s.createMultipartUpload(bucket, key, "application/octet-stream", nil, at)
		mustOK(t, e)
		ids[bucket+"/"+key] = id
	}
	cutoff := now.UTC().Truncate(24*time.Hour).AddDate(0, 0, -2)
	for i := 0; i < n; i++ {
		put("b", fmt.Sprintf("tmp/old-%04d", i), cutoff.Add(-time.Minute))
	}
	put("b", "tmp/boundary", cutoff)
	put("b", "tmp/young", cutoff.Add(time.Second))
	put("b", "keep/old", cutoff.Add(-time.Minute))
	put("outside", "tmp/old", cutoff.Add(-time.Minute))
	return ids, &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}
}
func ma3528Inspect(t *testing.T, s *Store, ids map[string]string) int {
	t.Helper()
	s.mu.Lock()
	defer s.mu.Unlock()
	missing := 0
	for key, id := range ids {
		_, ok := s.uploads[id]
		if strings.HasPrefix(key, "b/tmp/old-") {
			if !ok {
				missing++
			}
		} else if !ok {
			t.Fatal("outside/boundary session removed")
		}
	}
	return missing
}

func TestMA3533ChildExpiryCut(t *testing.T) {
	dir := os.Getenv("MA3533_CHILD_STORE")
	if dir == "" {
		t.Skip("child-only")
	}
	cut := os.Getenv("MA3533_CHILD_CUT")
	s, e := OpenStore(dir)
	mustOK(t, e)
	ma3528ExpiryWidth.Store(16)
	n := 0
	stop := func() {
		fmt.Println("MA3533 reached cut:", cut)
		for {
			time.Sleep(time.Second)
		}
	}
	if cut == "before-second-write" {
		testJournalFault = func(point string, _ int) (int, error) {
			if point == faultJournalWrite {
				n++
				if n == 2 {
					stop()
				}
			}
			return 0, nil
		}
	} else {
		want := hookAfterJournalSync
		if cut == "after-second-write-before-sync" {
			want = hookAfterJournalWriteBeforeSync
		}
		testHook = func(point string) {
			if point == want {
				n++
				if n == 2 {
					stop()
				}
			}
		}
	}
	now := time.Unix(1760000000, 0).UTC()
	done, e := s.expireMultipart(t.Context(), &multipartExpiryRule{Bucket: "b", Prefix: "tmp/", Days: 2}, now)
	t.Fatalf("expected parent to cut, completed=%d error=%v", done, e)
}

func TestMA3533ExpiryProcessCuts(t *testing.T) {
	useProductionLayout(t)
	defer ma3528ExpiryWidth.Store(0)
	ma3528ExpiryWidth.Store(16)
	for _, layout := range []string{"", "j2"} {
		t.Run(layout, func(t *testing.T) {
			t.Setenv("ZEROS3_JOURNAL_FORMAT", layout)
			for _, cut := range []string{"before-second-write", "after-second-write-before-sync", "after-second-sync"} {
				t.Run(cut, func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					mustOK(t, e)
					now := time.Unix(1760000000, 0).UTC()
					ids, rule := ma3528Fixture(t, s, now, 33)
					mustOK(t, s.Close())
					ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
					defer cancel()
					cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMA3533ChildExpiryCut$", "-test.v")
					cmd.Env = append(os.Environ(), "MA3533_CHILD_STORE="+dir, "MA3533_CHILD_CUT="+cut)
					reader, e := cmd.StdoutPipe()
					mustOK(t, e)
					var stderr bytes.Buffer
					cmd.Stderr = &stderr
					mustOK(t, cmd.Start())
					done := make(chan string, 1)
					reached := make(chan struct{})
					go func() {
						var b strings.Builder
						sc := bufio.NewScanner(reader)
						for sc.Scan() {
							line := sc.Text()
							b.WriteString(line + "\n")
							if strings.HasPrefix(line, "MA3533 reached cut: ") {
								close(reached)
							}
						}
						done <- b.String()
					}()
					select {
					case <-reached:
						mustOK(t, cmd.Process.Kill())
						if e := cmd.Wait(); e == nil {
							t.Fatal("child exited cleanly instead of being cut")
						}
						<-done
					case log := <-done:
						_ = cmd.Wait()
						t.Fatalf("child ended before cut: %s / %s", log, stderr.String())
					case <-ctx.Done():
						_ = cmd.Wait()
						t.Fatalf("child did not reach cut: %s", <-done)
					}
					s, e = OpenStore(dir)
					mustOK(t, e)
					defer s.Close()
					n := ma3528Inspect(t, s, ids)
					switch cut {
					case "before-second-write":
						if n != 16 {
							t.Fatalf("before second write: got %d expired, want 16", n)
						}
					case "after-second-sync":
						if n != 32 {
							t.Fatalf("after second sync: got %d expired, want 32", n)
						}
					default:
						// SIGKILL is not a power cut: the kernel may preserve records
						// already handed to it. Require prior durable group and no
						// later abort. J2 does not recover a torn partial group.
						if n < 16 || n > 32 || layout == "j2" && n != 16 && n != 32 {
							t.Fatalf("unconfirmed cut recovered invalid group prefix: %d", n)
						}
					}
					creds := Credentials{AccessKeyID: "audit", SecretAccessKey: "audit-secret"}
					const region = "us-east-1"
					signer := testSigner{accessKey: creds.AccessKeyID, secretKey: creds.SecretAccessKey, region: region}
					ts := httptest.NewServer(NewServer(s, creds, region))
					defer ts.Close()
					response := doSignedRequest(t, ts.Client(), ts.URL, signer, http.MethodGet, "/b?uploads", nil, nil)
					v, e := io.ReadAll(response.Body)
					response.Body.Close()
					mustOK(t, e)
					if response.StatusCode != http.StatusOK || bytes.Count(v, []byte("<Upload>")) != 36-n {
						t.Fatal("signed visible multipart roster disagrees with recovered prefix")
					}
					left, e := s.expireMultipart(t.Context(), rule, now)
					mustOK(t, e)
					if left != 33-n || ma3528Inspect(t, s, ids) != 33 {
						t.Fatal("expiry retry did not converge")
					}
					t.Logf("MA3533 cut layout=%q cut=%s expired=%d retry=%d", layout, cut, n, left)
				})
			}
		})
	}
	t.Log("MA3533 exact: confirmed abort prefix and protected controls across actual process termination")
}
