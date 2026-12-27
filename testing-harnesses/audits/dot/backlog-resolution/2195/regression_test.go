package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type part2195 struct {
	digest [32]byte
	data   []byte
}

func parts2195(b []byte, cdc bool) []part2195 {
	var p []part2195
	for len(b) > 0 {
		n := min(len(b), 512<<10)
		if cdc {
			n = findCDCBoundary(b)
		}
		v := b[:n]
		p = append(p, part2195{sha256.Sum256(v), v})
		b = b[n:]
	}
	return p
}
func TestBacklogNativeActionChunkMapping2195(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	old, e := os.ReadFile("/tmp/zs-base219/zeros3.go")
	must(e)
	newBody, e := os.ReadFile("/tmp/zs-base223/zeros3.go")
	must(e)
	want := sha256.Sum256(newBody)
	for _, cdc := range []bool{false, true} {
		src, dst := parts2195(old, cdc), parts2195(newBody, cdc)
		for _, mapped := range []bool{false, true} {
			t.Run(fmt.Sprintf("cdc=%t-mapped=%t", cdc, mapped), func(t *testing.T) {
				dir := t.TempDir()
				s, e := OpenStore(dir)
				must(e)
				defer s.Close()
				cred := Credentials{AccessKeyID: "LOCAL2195", SecretAccessKey: "LocalActionChunkMapping"}
				srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
				defer srv.Close()
				peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
				tr, e := s.FileTreeCreate()
				must(e)
				front := func() (*actFront, *httptest.Server) {
					f, e := newActFront(ctx, actionsConfig{Peer: peer, Tree: tr.Tree, Dir: t.TempDir(), CacheBytes: 16 << 20, MaxBlob: 32 << 20, Log: io.Discard})
					must(e)
					return f, httptest.NewServer(f)
				}
				upload := func(ts *httptest.Server, p part2195) {
					q, e := http.NewRequest("PUT", ts.URL+"/cas/"+hex.EncodeToString(p.digest[:]), bytes.NewReader(p.data))
					must(e)
					r, e := ts.Client().Do(q)
					must(e)
					defer r.Body.Close()
					b, e := io.ReadAll(r.Body)
					must(e)
					if r.StatusCode != 200 {
						t.Fatal("actual CAS upload", r.StatusCode, string(b))
					}
				}
				get := func(ts *httptest.Server, p part2195) {
					r, e := ts.Client().Get(ts.URL + "/cas/" + hex.EncodeToString(p.digest[:]))
					must(e)
					defer r.Body.Close()
					b, e := io.ReadAll(r.Body)
					must(e)
					if r.StatusCode != 200 || !bytes.Equal(b, p.data) {
						t.Fatal("actual exact native body", r.StatusCode)
					}
				}
				f, ts := front()
				have := map[[32]byte]bool{}
				for _, p := range src {
					if !have[p.digest] {
						upload(ts, p)
						have[p.digest] = true
					}
				}
				ts.Close()
				f.close()
				size := func() int64 {
					var n int64
					must(filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						if d.Type().IsRegular() {
							st, e := d.Info()
							if e != nil {
								return e
							}
							n += st.Size()
						}
						return nil
					}))
					return n
				}
				before := size()
				start := time.Now()
				f, ts = front()
				var wire int64
				var missing int
				if !mapped {
					upload(ts, part2195{want, newBody})
					wire = int64(len(newBody))
				} else {
					for _, p := range dst {
						if !have[p.digest] {
							upload(ts, p)
							have[p.digest] = true
							wire += int64(len(p.data))
							missing++
						}
					}
				}
				ts.Close()
				f.close()
				var metaBytes int
				if mapped {
					rd, e := s.FileTreeOpenReader(tr.Tree, 0)
					must(e)
					gen, commit := rd.root.Gen, rd.root.commit
					var ranges []RootRange
					for _, p := range dst {
						from := ComposeSource{Tree: tr.Tree, Generation: gen, Commitment: fmt.Sprintf("%x", commit), Path: actPath(actCASDir, p.digest)}
						n := int64(len(p.data))
						info, e := rd.Stat(from.Path)
						must(e)
						if info.Size != n {
							t.Fatal("native component size")
						}
						ranges = append(ranges, RootRange{From: &from, Length: &n})
					}
					// This uses local, already-present CAS file roots only. The native full
					// compose SHA is independent of the client's provided component names.
					parent := actPath(actCASDir, want)
					op := FileTreeOp{Op: "compose", Path: parent, All: true, Ranges: ranges, SHA256: fmt.Sprintf("%x", want)}
					raw, e := json.Marshal(op)
					must(e)
					metaBytes = len(raw)
					_, e = s.FileTreeApply(tr.Tree, FileTreeApplyOptions{Expect: gen, Commitment: commit}, func(fn func(int, *FileTreeOp) error) error {
						mk := FileTreeOp{Op: "mkdir", Path: filepath.ToSlash(filepath.Dir(parent)), All: true}
						if e := fn(1, &mk); e != nil {
							return e
						}
						return fn(2, &op)
					})
					must(e)
					rd.Close()
				}
				elapsed := time.Since(start)
				growth := size() - before
				f2, ts2 := front()
				get(ts2, part2195{want, newBody})
				if mapped {
					for _, p := range dst {
						get(ts2, p)
					}
				}
				ts2.Close()
				f2.close()
				rd, e := s.FileTreeOpenReader(tr.Tree, 0)
				must(e)
				v, e := s.actVerify(rd)
				rd.Close()
				must(e)
				if !v.OK {
					t.Fatal(v)
				}
				deep, e := s.Verify(true)
				must(e)
				if !deep.OK() {
					t.Fatal(deep.Issues)
				}
				t.Logf("actual source old=%d new=%d cdc=%t mapped=%t baseparts=%d targetparts=%d newly-uploaded=%d payload-upload=%d local-range-plan=%d disk-growth=%d wall=%v parent=%x", len(old), len(newBody), cdc, mapped, len(src), len(dst), missing, wire, metaBytes, growth, elapsed, want)
			})
		}
	}
}
