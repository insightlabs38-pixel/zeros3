package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeB2NDDeclaredCuts2107(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	p := "/tmp/zs-resume/studies/2107"
	raw, e := os.ReadFile(filepath.Join(p, "geometry.json"))
	must(e)
	type record struct {
		Name     string
		OldFile  string              `json:"old_file"`
		NewFile  string              `json:"new_file"`
		OldParts [][]json.RawMessage `json:"old_parts"`
		NewParts [][]json.RawMessage `json:"new_parts"`
		NewSHA   string              `json:"new_sha"`
	}
	var rows []record
	must(json.Unmarshal(raw, &rows))
	for _, r := range rows {
		t.Run(r.Name, func(t *testing.T) {
			a, e := os.ReadFile(r.OldFile)
			must(e)
			b, e := os.ReadFile(r.NewFile)
			must(e)
			h := sha256.Sum256(b)
			if hex.EncodeToString(h[:]) != r.NewSHA {
				t.Fatal("producer identity")
			}
			for _, cut := range []bool{false, true} {
				t.Run(fmt.Sprint("cut-", cut), func(t *testing.T) {
					s, e := OpenStore(t.TempDir())
					must(e)
					defer s.Close()
					must(s.CreateBucket("weather"))
					for i, x := range []struct {
						b []byte
						p [][]json.RawMessage
					}{{a, r.OldParts}, {b, r.NewParts}} {
						key := fmt.Sprint(i)
						sum := sha256.Sum256(x.b)
						if !cut {
							_, e = s.PutObject("weather", key, x.b, "application/octet-stream", nil)
							must(e)
						} else {
							req := ComposeRequest{Version: 2, Bucket: "weather", Key: key, CutAtRanges: true, SHA256: hex.EncodeToString(sum[:])}
							n := int64(len(x.b))
							req.Size = &n
							end := 0
							for _, v := range x.p {
								var off, n int
								must(json.Unmarshal(v[0], &off))
								must(json.Unmarshal(v[1], &n))
								if off != end || n <= 0 || n > len(x.b)-off {
									t.Fatal("physical geometry")
								}
								req.Ranges = append(req.Ranges, ComposeRange{Data: x.b[off : off+n]})
								end += n
							}
							if end != len(x.b) {
								t.Fatal("incomplete components")
							}
							got, e := s.Compose(context.Background(), req)
							must(e)
							if got.SHA256 != req.SHA256 {
								t.Fatal("native body identity")
							}
						}
						_, got, e := s.GetObject("weather", key)
						must(e)
						if !bytes.Equal(got, x.b) {
							t.Fatal("native whole identity")
						}
						must(os.WriteFile(filepath.Join(p, fmt.Sprintf("native-%s-%t-%d.b2nd", r.Name, cut, i)), got, 0600))
					}
					_, m0, e := s.headServed("weather", "0")
					must(e)
					_, m1, e := s.headServed("weather", "1")
					must(e)
					if m0.base != 0 || m1.base != 0 {
						t.Fatal("unexpected paged small manifest")
					}
					known := map[[32]byte]bool{}
					for i := range m0.chunkCount() {
						known[m0.sum(i)] = true
					}
					var reused, missing int64
					for i := range m1.chunkCount() {
						if known[m1.sum(i)] {
							reused += m1.length(i)
						} else {
							missing += m1.length(i)
						}
					}
					if reused+missing != int64(len(b)) {
						t.Fatal("coverage")
					}
					v, e := s.Verify(true)
					must(e)
					if !v.OK() {
						t.Fatal(v.Issues)
					}
					t.Logf("actual native %s cut=%t old=%d new=%d reused=%d missing=%d total=%d", r.Name, cut, m0.chunkCount(), m1.chunkCount(), reused, missing, len(b))
				})
			}
		})
	}
}
