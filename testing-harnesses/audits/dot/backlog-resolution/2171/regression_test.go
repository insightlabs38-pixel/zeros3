package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBacklogNativeStaticSDistMetadata2171(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2170"
	raw, e := os.ReadFile(dir + "/manifest.json")
	must(e)
	var rows []struct {
		Name, File, SHA256, MetadataSHA256 string
		Bytes, MetadataBytes               int64
	}
	// Explicit tags for independent producer.
	var input []struct {
		Name           string
		File           string
		SHA256         string
		Bytes          int64
		MetadataSHA256 string `json:"metadata_sha256"`
		MetadataBytes  int64  `json:"metadata_bytes"`
	}
	must(json.Unmarshal(raw, &input))
	for _, x := range input {
		rows = append(rows, struct {
			Name, File, SHA256, MetadataSHA256 string
			Bytes, MetadataBytes               int64
		}{x.Name, x.File, x.SHA256, x.MetadataSHA256, x.Bytes, x.MetadataBytes})
	}
	raw, e = os.ReadFile(dir + "/results.json")
	must(e)
	var probes []struct {
		File     string
		Eligible bool
	}
	must(json.Unmarshal(raw, &probes))
	eligible := map[string]bool{}
	for _, q := range probes {
		eligible[q.File] = q.Eligible
	}
	if len(rows) != 9 || len(probes) != 9 {
		t.Fatal("actual source metadata panel incomplete")
	}
	ctx := context.Background()
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	q := func(src ...string) PackagesBuild {
		r := PackagesBuild{Version: packagesAPI, Tree: newUUIDv7(), Create: true, hostDirs: true}
		for _, x := range src {
			r.Sources = append(r.Sources, PackageSource{Dir: x})
		}
		return r
	}
	old, e := s.stockPackagesBuild2171(ctx, q(dir+"/sdists"))
	must(e)
	cur, e := s.PackagesBuild(ctx, q(dir+"/sdists"))
	must(e)
	if cur.Root == old.Root || cur.Files-old.Files != 5 || cur.Bytes-old.Bytes != 19119 {
		t.Fatal("expected five exact static sidecars", old, cur)
	}
	check := func(r *PackagesBuilt) {
		v, e := s.PackagesVerify(ctx, r.Tree, r.Generation)
		must(e)
		if !v.OK || v.Root != r.Root {
			t.Fatal("native verification", v)
		}
	}
	check(old)
	check(cur)
	export := func(r *PackagesBuilt) string {
		var b bytes.Buffer
		must(s.PackagesExport(ctx, r.Tree, r.Generation, "", &b, nil))
		p := filepath.Join(t.TempDir(), "export")
		h, e := psExtract(&b, p)
		must(e)
		if h.Root != r.Root {
			t.Fatal("export exact root")
		}
		v, e := PackagesCheck(ctx, p)
		must(e)
		if !v.OK {
			t.Fatal("directory proof", v)
		}
		return p
	}
	oldDir, newDir := export(old), export(cur)
	for _, src := range [][]string{{oldDir}, {oldDir, dir + "/sdists"}, {dir + "/sdists", oldDir}, {newDir}} {
		b, e := s.PackagesBuild(ctx, q(src...))
		must(e)
		want := old.Root
		if src[0] == newDir {
			want = cur.Root
		}
		if b.Root != want {
			t.Fatal("old/new source representation replay", src, b.Root, want)
		}
		check(b)
	}
	hraw, e := os.ReadFile(filepath.Join(newDir, psHeadFile))
	must(e)
	h, e := parsePackageHead(hraw)
	must(e)
	server := httptest.NewServer(newPSServer(h, func(_ context.Context, p string) (io.ReadCloser, error) {
		return os.Open(filepath.Join(newDir, filepath.FromSlash(p)))
	}))
	defer server.Close()
	get := func(p, accept string) (int, []byte) {
		r, e := http.NewRequest("GET", server.URL+p, nil)
		must(e)
		if accept != "" {
			r.Header.Set("Accept", accept)
		}
		resp, e := server.Client().Do(r)
		must(e)
		defer resp.Body.Close()
		b, e := io.ReadAll(resp.Body)
		must(e)
		return resp.StatusCode, b
	}
	for _, r := range rows {
		data, e := os.ReadFile(filepath.Join(newDir, filepath.FromSlash(psPyFiles+r.File)))
		must(e)
		sum := sha256.Sum256(data)
		if hex.EncodeToString(sum[:]) != r.SHA256 {
			t.Fatal("actual package bytes", r.File)
		}
		name := psPyNormalize(r.Name)
		status, html := get("/simple/"+name+"/", "")
		if status != 200 {
			t.Fatal(status)
		}
		status, js := get("/simple/"+name+"/", "application/vnd.pypi.simple.v1+json")
		if status != 200 {
			t.Fatal(status)
		}
		var page struct {
			Files []struct {
				CoreMetadata any `json:"core-metadata"`
			}
		}
		must(json.Unmarshal(js, &page))
		if len(page.Files) != 1 {
			t.Fatal("wrong project files")
		}
		status, meta := get("/files/"+r.File+".metadata", "")
		if eligible[r.File] {
			sh := sha256.Sum256(meta)
			if status != 200 || hex.EncodeToString(sh[:]) != r.MetadataSHA256 || int64(len(meta)) != r.MetadataBytes || !strings.Contains(string(html), "data-core-metadata=\"sha256="+r.MetadataSHA256+"\"") {
				t.Fatal("actual static metadata sidecar", r.File, status)
			}
			if got, ok := page.Files[0].CoreMetadata.(map[string]any); !ok || got["sha256"] != r.MetadataSHA256 {
				t.Fatal("actual JSON metadata", page)
			}
		} else if status != 404 || strings.Contains(string(html), "data-core-metadata") || page.Files[0].CoreMetadata != false {
			t.Fatal("dynamic/legacy falsely advertised", r.File, status)
		}
	}
	// Existing immutable old set stays unchanged on a raw-source incremental repeat.
	repeat := q(dir + "/sdists")
	repeat.Tree = old.Tree
	repeat.Create = false
	repeat.Expect = old.Generation
	no, e := s.PackagesBuild(ctx, repeat)
	must(e)
	if no.Status != "unchanged" || no.Root != old.Root {
		t.Fatal("historical no-op changed", no)
	}
	for _, r := range rows {
		if eligible[r.File] {
			p := filepath.Join(newDir, filepath.FromSlash(psPyFiles+r.File+".metadata"))
			b, e := os.ReadFile(p)
			must(e)
			b[0] ^= 1
			must(os.WriteFile(p, b, 0644))
			v, e := PackagesCheck(ctx, newDir)
			must(e)
			if v.OK {
				t.Fatal("changed metadata accepted")
			}
			b[0] ^= 1
			must(os.WriteFile(p, b, 0644))
			break
		}
	}
	for _, v := range []string{"2.1", "2.6", "2.4\nDynamic: requires-dist", "2.4\nMetadata-Version: 2.4", "2.4\nName: again"} {
		m, e := psPyMetaParse([]byte("Metadata-Version: " + v + "\nName: test\nVersion: 1\n\n"))
		must(e)
		if m.staticSDist() {
			t.Fatal("unqualified metadata accepted", v)
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	t.Logf("actual nine official sdists, five byte-exact static sidecars %d bytes; old/new immutable roots and fresh export reconstruction verified", cur.Bytes-old.Bytes)
}
