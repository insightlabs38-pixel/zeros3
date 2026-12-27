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
	"path"
	"path/filepath"
	"testing"
	"time"
)

type mapPart2209 struct {
	SHA            string
	Offset, Length int64
}
type mapping2209 struct {
	Parent string
	Size   int64
	Parts  []mapPart2209
}

func TestBacklogNativeActionMappingRematerialize2209(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ctx := context.Background()
	for _, c := range []struct {
		name, p string
		cdc     bool
	}{{"compiler-cdc", "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/pkg/tool/linux_amd64/compile", true}, {"oci-fixed", "/tmp/zs-resume/oci-fixtures/0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff.tar", false}} {
		t.Run(c.name, func(t *testing.T) {
			raw, e := os.ReadFile(c.p)
			must(e)
			raw = raw[:min(len(raw), 12<<20)]
			sum := sha256.Sum256(raw)
			id := hex.EncodeToString(sum[:])
			parent := actPath(actCASDir, sum)
			mapping := mapping2209{Parent: id, Size: int64(len(raw))}
			for at := 0; at < len(raw); {
				n := min(len(raw)-at, 512<<10)
				if c.cdc {
					n = findCDCBoundary(raw[at:])
				}
				h := sha256.Sum256(raw[at : at+n])
				mapping.Parts = append(mapping.Parts, mapPart2209{hex.EncodeToString(h[:]), int64(at), int64(n)})
				at += n
			}
			encoded, e := json.Marshal(mapping)
			must(e)
			mappingPath := "mapping-proof/" + id + ".json"
			dir := t.TempDir()
			s, e := OpenStore(dir)
			must(e)
			defer func() { s.Close() }()
			cred := Credentials{AccessKeyID: "LOCAL2209", SecretAccessKey: "NativeMappingSplitProof"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			defer srv.Close()
			peer := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Workers: 2, Out: io.Discard}
			root, e := s.FileTreeCreate()
			must(e)
			front := func() (*actFront, *httptest.Server) {
				f, e := newActFront(ctx, actionsConfig{Peer: peer, Tree: root.Tree, Dir: t.TempDir(), CacheBytes: 16 << 20, MaxBlob: 32 << 20, Log: io.Discard})
				must(e)
				return f, httptest.NewServer(f)
			}
			request := func(ts *httptest.Server, method, name string, body []byte) (int, []byte) {
				q, e := http.NewRequest(method, ts.URL+"/cas/"+name, bytes.NewReader(body))
				must(e)
				r, e := ts.Client().Do(q)
				must(e)
				defer r.Body.Close()
				b, e := io.ReadAll(r.Body)
				must(e)
				return r.StatusCode, b
			}
			f, ts := front()
			code, msg := request(ts, "PUT", id, raw)
			if code != 200 {
				t.Fatal(code, string(msg))
			}
			ts.Close()
			f.close()
			disk := func() int64 {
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
			component := func(k string) string { v, e := decodeHexSHA256(k); must(e); return actPath(actCASDir, v) }
			apply := func(rd *FileTreeReader, ops []FileTreeOp) FileTreeApplied {
				a, e := s.FileTreeApply(root.Tree, FileTreeApplyOptions{Expect: rd.root.Gen, Commitment: rd.root.commit}, func(fn func(int, *FileTreeOp) error) error {
					for i := range ops {
						if e := fn(i+1, &ops[i]); e != nil {
							return e
						}
					}
					return nil
				})
				must(e)
				return a
			}
			split := func(initial bool) (int, int64, time.Duration) {
				rd, e := s.FileTreeOpenReader(root.Tree, 0)
				must(e)
				defer rd.Close()
				before := disk()
				now := time.Now()
				var ops []FileTreeOp
				dirs := map[string]bool{}
				seen := map[string]bool{}
				missing := 0
				ensure := func(p string) {
					d := path.Dir(p)
					if !dirs[d] {
						dirs[d] = true
						ops = append(ops, FileTreeOp{Op: "mkdir", Path: d, All: true})
					}
				}
				for _, q := range mapping.Parts {
					p := component(q.SHA)
					if seen[p] {
						continue
					}
					seen[p] = true
					if fi, e := rd.Stat(p); e == nil && fi.Size == q.Length {
						continue
					}
					ensure(p)
					from := ComposeSource{Tree: root.Tree, Generation: rd.root.Gen, Commitment: fmt.Sprintf("%x", rd.root.commit), Path: parent}
					n := q.Length
					ops = append(ops, FileTreeOp{Op: "compose", Path: p, All: true, Ranges: []RootRange{{From: &from, Offset: q.Offset, Length: &n}}, SHA256: q.SHA})
					missing++
				}
				if initial {
					ensure(mappingPath)
					ops = append(ops, FileTreeOp{Op: "put", Path: mappingPath, Data: encoded})
				}
				if len(ops) > 0 {
					apply(rd, ops)
				}
				return missing, disk() - before, time.Since(now)
			}
			first, grow1, d1 := split(true)
			if first == 0 {
				t.Fatal("no new named components")
			}
			check := func(missing map[string]bool, absentParent bool) {
				f, ts := front()
				defer func() { ts.Close(); f.close() }()
				code, v := request(ts, "GET", id, nil)
				if absentParent {
					if code != 404 {
						t.Fatal("parent still live", code)
					}
				} else if code != 200 || !bytes.Equal(v, raw) {
					t.Fatal("exact parent GET", code)
				}
				seen := map[string]bool{}
				for _, q := range mapping.Parts {
					if seen[q.SHA] {
						continue
					}
					seen[q.SHA] = true
					code, v := request(ts, "GET", q.SHA, nil)
					if missing[q.SHA] {
						if code != 404 {
							t.Fatal("component still named", code)
						}
					} else if code != 200 || !bytes.Equal(v, raw[q.Offset:q.Offset+q.Length]) {
						t.Fatal("exact independently named component", q.SHA, code)
					}
				}
			}
			check(nil, false)
			// Ordinary independent removal of component names, without touching parent.
			// Parent's native extent closure remains, not a claim of generic REAPI TTL.
			rd, e := s.FileTreeOpenReader(root.Tree, 0)
			must(e)
			missing := map[string]bool{}
			seen := map[string]bool{}
			var rm []FileTreeOp
			for i, q := range mapping.Parts {
				if seen[q.SHA] {
					continue
				}
				seen[q.SHA] = true
				if i%3 == 0 {
					missing[q.SHA] = true
					rm = append(rm, FileTreeOp{Op: "remove", Path: component(q.SHA)})
				}
			}
			apply(rd, rm)
			rd.Close()
			_, e = s.FileTreeRetain(root.Tree, 1)
			must(e)
			check(missing, false)
			recreated, grow2, d2 := split(false)
			if recreated != len(missing) {
				t.Fatal("exact current missing names", recreated, len(missing))
			}
			check(nil, false)
			// The reverse path is also exact even after the independently named parent retires.
			rd, e = s.FileTreeOpenReader(root.Tree, 0)
			must(e)
			apply(rd, []FileTreeOp{{Op: "remove", Path: parent}})
			rd.Close()
			_, e = s.FileTreeRetain(root.Tree, 1)
			must(e)
			check(nil, true)
			rd, e = s.FileTreeOpenReader(root.Tree, 0)
			must(e)
			var ranges []RootRange
			for _, q := range mapping.Parts {
				from := ComposeSource{Tree: root.Tree, Generation: rd.root.Gen, Commitment: fmt.Sprintf("%x", rd.root.commit), Path: component(q.SHA)}
				n := q.Length
				ranges = append(ranges, RootRange{From: &from, Length: &n})
			}
			before := disk()
			now := time.Now()
			apply(rd, []FileTreeOp{{Op: "compose", Path: parent, All: true, Ranges: ranges, SHA256: id}})
			rd.Close()
			revGrow := disk() - before
			revWall := time.Since(now)
			check(nil, false)
			rd, e = s.FileTreeOpenReader(root.Tree, 0)
			must(e)
			actual, e := rd.Open(mappingPath)
			must(e)
			v, e := io.ReadAll(io.NewSectionReader(actual, 0, actual.Info.Size))
			must(e)
			if !bytes.Equal(v, encoded) {
				t.Fatal("durable mapping record changed")
			}
			proof, e := s.actVerify(rd)
			rd.Close()
			must(e)
			if !proof.OK {
				t.Fatal(proof)
			}
			srv.Close()
			must(s.Close())
			s, e = OpenStore(dir)
			must(e)
			rd, e = s.FileTreeOpenReader(root.Tree, 0)
			must(e)
			proof, e = s.actVerify(rd)
			rd.Close()
			must(e)
			if !proof.OK {
				t.Fatal(proof)
			}
			deep, e := s.Verify(true)
			must(e)
			if !deep.OK() {
				t.Fatal(deep.Issues)
			}
			t.Logf("actual cache parent=%d mode_cdc=%t ordered=%d first_named=%d first_disk_growth=%d first_wall=%v mapping_bytes=%d retired_recreated=%d recreate_disk_growth=%d recreate_wall=%v reverse_growth=%d reverse_wall=%v exact parent/components/reopen", len(raw), c.cdc, len(mapping.Parts), first, grow1, d1, len(encoded), recreated, grow2, d2, revGrow, revWall)
		})
	}
}
