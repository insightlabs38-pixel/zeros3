package main

import (
	"archive/tar"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestBacklogOCIChunkedPhysical1619(t *testing.T) {
	const stem = "0e427c87cfcbd2628f9779860e52122099c00eeb3d7ceb57e50533615584e4ff"
	const diff = "9efc800a28724ad1ee1f3ee2516af1b103633e855a1aec99a8680015d02113b4"
	const cfg = "49dd92c9fa44bdb94958f96f88ac51e95dc7b64ae5b934775619eb98624d6009"
	const man = "e7a15ac417a13d1df055ab76d1bde8781254de89c770c5990f205b11b83990b6"
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	p := os.Getenv("ZEROS3_1596_FIXTURES")
	read := func(name string) []byte { b, e := os.ReadFile(filepath.Join(p, name)); check(e); return b }
	sha := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	raw, plain, config, manifest := read(stem+".zst"), read(stem+".tar"), read(cfg+".json"), read(man+".json")
	if sha(raw) != stem || sha(plain) != diff || sha(config) != cfg || sha(manifest) != man {
		t.Fatal("actual public identities")
	}
	var descriptor struct {
		Config struct{ Digest string }
		Layers []struct {
			Digest      string
			Size        int64
			Annotations map[string]string
		}
	}
	check(json.Unmarshal(manifest, &descriptor))
	var configuration struct {
		Rootfs struct {
			DiffIDs []string `json:"diff_ids"`
		}
	}
	check(json.Unmarshal(config, &configuration))
	if descriptor.Config.Digest != "sha256:"+cfg || len(descriptor.Layers) != 1 || descriptor.Layers[0].Digest != "sha256:"+stem || descriptor.Layers[0].Size != int64(len(raw)) || !slices.Equal(configuration.Rootfs.DiffIDs, []string{"sha256:" + diff}) {
		t.Fatal("descriptor")
	}
	s, err := OpenStore(t.TempDir())
	check(err)
	defer s.Close()
	tree, err := s.FileTreeCreate()
	check(err)
	f, err := os.Open(filepath.Join(p, stem+".zst"))
	check(err)
	defer f.Close()
	path := ociBlobDir + stem
	cut, src, err := ociCut(f, int64(len(raw)), sha256.Sum256(raw), path)
	check(err)
	for id, v := range src {
		b, e := v.read(f)
		check(e)
		if sha256.Sum256(b) != id {
			t.Fatal("native chunk")
		}
		_, e = s.casWriteSum(id, b)
		check(e)
	}
	res, err := s.ociCommit(tree.Tree, &ociSet{gen: tree.Gen, commit: tree.commit, files: []ociFile{cut}}, 0)
	check(err)
	if res.Status != "committed" {
		t.Fatal(res.Status)
	}
	cred := Credentials{AccessKeyID: "LOCAL1619", SecretAccessKey: "OwnedPhysicalReference"}
	srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
	defer srv.Close()
	client := func(cache int64, dir string) *ociClient {
		c, e := newOCIClient(ociConfig{Peer: syncClientConfig{Endpoint: srv.URL, Bucket: "b", Key: "k", Creds: cred, Region: "us-east-1"}, Tree: tree.Tree, Dir: dir, CacheBytes: cache, Log: io.Discard})
		check(e)
		return c
	}
	get := func(c *ociClient) *ociFile {
		set, e := c.get(t.Context(), 0, "", 0, path)
		check(e)
		if len(set.files) != 1 || set.files[0].size != int64(len(raw)) || set.files[0].how != ociChunks || set.gen != res.Generation {
			t.Fatal("actual native described identity")
		}
		return &set.files[0]
	}
	fetch := func(c *ociClient, f *ociFile, lo, hi int64) []byte {
		var b bytes.Buffer
		check(c.stream(t.Context(), f, lo, hi, &b))
		if !bytes.Equal(b.Bytes(), raw[lo:hi]) {
			t.Fatal("actual selected bytes", lo, hi)
		}
		return b.Bytes()
	}
	decode := func(b []byte) []byte {
		cmd := exec.Command("zstd", "-q", "-d", "-c")
		cmd.Stdin = bytes.NewReader(b)
		o, e := cmd.Output()
		check(e)
		return o
	}
	// A separate full native signed read is the initial proof; no caching is shared.
	full := client(0, t.TempDir())
	ff := get(full)
	whole := fetch(full, ff, 0, ff.size)
	if sha(whole) != stem || sha(decode(whole)) != diff {
		t.Fatal("full native compressed and decoded identities")
	}
	t.Logf("oci1619 full nominal=%d fetch=%d wire=%d message=%d chunks=%d", len(whole), full.stats.FetchedBytes, full.stats.FetchedWire, full.stats.MessageBytes, len(ff.chunks))
	type entry struct {
		Name, Type, Digest, LinkName string
		Size, Offset                 int64
		Mode                         int
	}
	type toc struct {
		Version int
		Entries []entry
	}
	type oracle struct {
		Type string
		Mode int
		Size int64
		Link string
		Body []byte
	}
	want := map[string]oracle{}
	tr := tar.NewReader(bytes.NewReader(plain))
	for {
		h, e := tr.Next()
		if e == io.EOF {
			break
		}
		check(e)
		name := strings.TrimRight(h.Name, "/")
		typ := "other"
		switch h.Typeflag {
		case tar.TypeReg, tar.TypeRegA:
			typ = "reg"
		case tar.TypeDir:
			typ = "dir"
		case tar.TypeSymlink:
			typ = "symlink"
		}
		b, e := io.ReadAll(tr)
		check(e)
		if _, ok := want[name]; ok {
			t.Fatal("duplicate tar name")
		}
		want[name] = oracle{typ, int(h.Mode) & 07777, h.Size, h.Linkname, b}
	}
	metadata := func(c *ociClient, f *ociFile) (toc, int64) {
		footer := fetch(c, f, f.size-48, f.size)
		u := binary.LittleEndian
		off, cl, ul := int64(u.Uint64(footer[8:])), int64(u.Uint64(footer[16:])), int64(u.Uint64(footer[24:]))
		if u.Uint32(footer) != 0x184d2a50 || u.Uint32(footer[4:]) != 40 || u.Uint64(footer[32:]) != 1 || string(footer[40:]) != "GnUlInUx" || off <= 8 || cl <= 0 || cl > 16<<20 || ul <= 0 || ul > 64<<20 || off+cl != f.size-48 {
			t.Fatal("historical footer")
		}
		a := descriptor.Layers[0].Annotations
		if a["io.containers.zstd-chunked.manifest-position"] != fmt.Sprint(off) {
			t.Fatal("annotation offset")
		}
		data := fetch(c, f, off-8, off+cl)
		if u.Uint32(data) != 0x184d2a50 || int64(u.Uint32(data[4:])) != cl {
			t.Fatal("TOC frame")
		}
		decoded := decode(data[8:])
		if int64(len(decoded)) != ul || a["containerd.io/snapshot/stargz/toc.digest"] != "sha256:"+sha(decoded) || a["io.containers.zstd-chunked.manifest-checksum"] != "sha256:"+sha(decoded) {
			t.Fatal("TOC identity")
		}
		var t0 toc
		check(json.Unmarshal(decoded, &t0))
		if t0.Version != 1 || len(t0.Entries) != len(want) {
			t.Fatal("TOC geometry")
		}
		return t0, off - 8
	}
	d := t.TempDir()
	cold := client(8<<20, d)
	cf := get(cold)
	table, limit := metadata(cold, cf)
	t.Logf("oci1619 metadata cold nominal=7757 fetch=%d wire=%d message=%d", cold.stats.FetchedBytes, cold.stats.FetchedWire, cold.stats.MessageBytes)
	var selected []entry
	seen := map[string]bool{}
	for _, e := range table.Entries {
		name := strings.TrimRight(e.Name, "/")
		o, ok := want[name]
		if !ok || seen[name] || e.Type != o.Type || e.Mode&07777 != o.Mode || e.Size != o.Size || e.Type == "symlink" && e.LinkName != o.Link {
			t.Fatal("metadata mismatch", name, e, o.Type, o.Mode, o.Size)
		}
		seen[name] = true
		if e.Type == "reg" {
			if e.Digest != "sha256:"+sha(o.Body) {
				t.Fatal("file digest")
			}
			if e.Size > 0 {
				selected = append(selected, e)
			}
		}
	}
	if len(seen) != len(want) || len(selected) != 70 {
		t.Fatal("exact table", len(seen), len(selected))
	}
	slices.SortFunc(selected, func(a, b entry) int {
		if a.Offset < b.Offset {
			return -1
		}
		if a.Offset > b.Offset {
			return 1
		}
		return 0
	})
	for _, name := range []string{"bin/busybox", "lib/ld-musl-x86_64.so.1", "etc/alpine-release", "etc/apk/repositories", "etc/passwd"} {
		i := slices.IndexFunc(selected, func(x entry) bool { return x.Name == name })
		if i < 0 {
			t.Fatal(name)
		}
		e := selected[i]
		end := limit
		if i+1 < len(selected) {
			end = selected[i+1].Offset
		}
		if e.Offset <= 0 || end <= e.Offset || end > limit || e.Size > 16<<20 {
			t.Fatal("range geometry")
		}
		// Independent cold client for every selected file, then reopen its cache.
		dir := t.TempDir()
		c := client(8<<20, dir)
		file := get(c)
		metadata(c, file)
		metaFetch, metaWire := c.stats.FetchedBytes, c.stats.FetchedWire
		start := time.Now()
		b := decode(fetch(c, file, e.Offset, end))
		if int64(len(b)) < e.Size || !bytes.Equal(b[:e.Size], want[name].Body) {
			t.Fatal("selected body", name)
		}
		t.Logf("oci1619 name=%s body=%d nominal=%d metadata_fetch=%d metadata_wire=%d select_fetch=%d select_wire=%d elapsed_ns=%d", name, e.Size, end-e.Offset, metaFetch, metaWire, c.stats.FetchedBytes-metaFetch, c.stats.FetchedWire-metaWire, time.Since(start).Nanoseconds())
		warm := client(8<<20, dir)
		wf := get(warm)
		metadata(warm, wf)
		b = decode(fetch(warm, wf, e.Offset, end))
		if !bytes.Equal(b[:e.Size], want[name].Body) || warm.stats.FetchedBytes != 0 || warm.stats.FetchedWire != 0 {
			t.Fatal("warm exact", name, warm.stats)
		}
		t.Logf("oci1619 warm name=%s cached=%d message=%d", name, warm.stats.CachedBytes, warm.stats.MessageBytes)
	}
	report, e := s.Verify(true)
	check(e)
	if !report.OK() {
		t.Fatal(report.Issues)
	}
}
