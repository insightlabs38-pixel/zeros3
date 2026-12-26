package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogNativeFieldProjection1955(t *testing.T) {
	dir := "/tmp/zs-resume/studies/1941/data"
	out := "/tmp/zs-resume/studies/1955/output"
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	ok(os.MkdirAll(out, 0700))
	raw, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	ok(e)
	var fixtures []struct {
		Name, SHA256 string
		Bytes        int
		Missing      bool
	}
	ok(json.Unmarshal(raw, &fixtures))
	fields := []pqFieldProjection{{1, "descriptive_text_for_today_β"}, {2, "ordinal_today"}}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	ok(s.CreateBucket("data"))
	creds := Credentials{AccessKeyID: "LOCAL1955", SecretAccessKey: "owned-local-fixture-only"}
	server := httptest.NewServer(NewServer(s, creds, "us-east-1"))
	defer server.Close()
	cfg := syncClientConfig{Endpoint: server.URL, Creds: creds, Region: "us-east-1"}
	for _, f := range fixtures {
		t.Run(f.Name, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join(dir, f.Name+".parquet"))
			ok(e)
			if len(b) != f.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != f.SHA256 {
				t.Fatal("source identity")
			}
			read := func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(b))-n {
					return nil, io.ErrUnexpectedEOF
				}
				return b[off : off+n], nil
			}
			rs, total, e := pqProjectFields(int64(len(b)), read, fields, nil)
			_, putErr := s.PutObject("data", f.Name, b, "application/vnd.apache.parquet", nil)
			ok(putErr)
			src, dst := [2]string{"data", f.Name}, [2]string{"data", f.Name + ".view"}
			if f.Missing {
				if e == nil {
					t.Fatal("absent ID silently resolved by name")
				}
				if _, e = datasetColumnsSelected(cfg, src, dst, nil, fields, nil, nil); e == nil {
					t.Fatal("remote accepted absent ID")
				}
				return
			}
			ok(e)
			var native []byte
			var reused int64
			for _, x := range rs {
				if x.Source == nil {
					native = append(native, x.Data...)
					continue
				}
				p, e := read(x.Offset, *x.Length)
				ok(e)
				native = append(native, p...)
				reused += *x.Length
			}
			if int64(len(native)) != total || reused == 0 {
				t.Fatal("native plan")
			}
			or, e := pqReadMeta(int64(len(native)), func(off, n int64) ([]byte, error) {
				if off < 0 || n < 0 || off > int64(len(native))-n {
					return nil, io.ErrUnexpectedEOF
				}
				return native[off : off+n], nil
			}, 0)
			ok(e)
			if len(or.names) != 2 || or.names[0] != fields[0].Name || or.names[1] != fields[1].Name {
				t.Fatal("target native schema", or.names)
			}

			ok(os.WriteFile(filepath.Join(out, f.Name+".parquet"), native, 0600))
			r, e := datasetColumnsSelected(cfg, src, dst, nil, fields, nil, map[string]string{"Content-Type": "application/json"})
			ok(e)
			if r.Bytes != total {
				t.Fatal("client compose size")
			}
			got, e := datasetOpen(cfg, dst[0], dst[1])
			ok(e)
			remote, e := got.read(0, got.size)
			ok(e)
			if !bytes.Equal(remote, native) {
				t.Fatal("native signed local compose identity")
			}
			for _, bad := range [][]pqFieldProjection{{{1, "a"}, {1, "b"}}, {{1, "a"}, {2, "a"}}, {{1, ""}}, {{1000, "x"}}} {
				if _, _, e = pqProjectFields(int64(len(b)), read, bad, nil); e == nil {
					t.Fatal("invalid field map accepted", bad)
				}
			}
			legacy, _, e := pqProject(int64(len(b)), read, nil, nil)
			ok(e)
			if len(legacy) == 0 {
				t.Fatal("legacy projection")
			}
			t.Logf("case=%s rows=4000 reused_source=%d total=%d exact_native_signed_compose=true", f.Name, reused, total)
		})
	}
	v, e := s.Verify(true)
	ok(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
