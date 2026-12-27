package main

import (
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

type diffReceipt2230 struct {
	Config string   `json:"config"`
	Layers []string `json:"layers"`
	Diffs  []string `json:"diffs"`
	Chain  string   `json:"chain"`
}

func layerDiff2230(files *ckFiles, b *expBlob) (string, error) {
	if b == nil || b.path == "" {
		return "", fmt.Errorf("unavailable layer")
	}
	f, e := files.open(b.path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	r := io.NewSectionReader(f, 0, files.size[b.path])
	h := sha256.New()
	mt := b.desc.MediaType
	switch {
	case b.recipe != "" || strings.HasSuffix(mt, ".tar") || strings.HasSuffix(mt, "tar.v1"):
		_, e = io.Copy(h, r)
	case strings.HasSuffix(mt, "+gzip") || strings.HasSuffix(mt, ".tar.gzip"):
		var z *gzip.Reader
		z, e = gzip.NewReader(r)
		if e == nil {
			_, e = io.Copy(h, z)
			e = cmpErr(e, z.Close())
		}
	case strings.HasSuffix(mt, "+zstd"):
		_, e = repZSDecodePlain(r, h, repZstdLimits())
	default:
		return "", fmt.Errorf("unsupported layer %s", mt)
	}
	if e != nil {
		return "", e
	}
	return fmt.Sprintf("sha256:%x", h.Sum(nil)), nil
}
func chain2230(diffs []string) string {
	if len(diffs) == 0 {
		return ""
	}
	c := diffs[0]
	for _, d := range diffs[1:] {
		c = fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(c+" "+d)))
	}
	return c
}
func diffCheck2230(want, got []string) error {
	if !reflect.DeepEqual(want, got) {
		return fmt.Errorf("ordered DiffIDs differ")
	}
	return nil
}
func TestBacklogNativeOCIOrderedDiffIDs2230(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := "/tmp/zs-resume/studies/2230"
	b, e := os.ReadFile(dir + "/fixture.json")
	must(e)
	var want map[string]diffReceipt2230
	must(json.Unmarshal(b, &want))
	files, e := ckHostFiles(dir + "/layout")
	must(e)
	d, e := expDerive(files, ExperimentRole{Member: "image", Role: "image"}, nil, true)
	must(e)
	fl, e := expParseFiles(d.files)
	must(e)
	_, blobs, e := expImageGraph(files, fl)
	must(e)
	read := func(b *expBlob) ([]byte, error) {
		if b == nil || b.path == "" || b.recipe != "" {
			return nil, fmt.Errorf("metadata blob")
		}
		f, e := files.open(b.path)
		if e != nil {
			return nil, e
		}
		defer f.Close()
		return io.ReadAll(io.NewSectionReader(f, 0, files.size[b.path]))
	}
	cache := map[string]string{}
	actual := map[string]diffReceipt2230{}
	decoded := 0
	for digest, w := range want {
		b, e := read(blobs[digest])
		must(e)
		doc, e := parseOCIDoc(b, blobs[digest].desc.MediaType)
		must(e)
		if doc.Config == nil || doc.Subject != nil || doc.ArtifactType != "" {
			t.Fatal("fixture manifest")
		}
		b, e = read(blobs[doc.Config.Digest])
		must(e)
		var cfg struct {
			RootFS struct {
				Type    string   `json:"type"`
				DiffIDs []string `json:"diff_ids"`
			} `json:"rootfs"`
		}
		must(json.Unmarshal(b, &cfg))
		if cfg.RootFS.Type != "layers" {
			t.Fatal(cfg)
		}
		a := diffReceipt2230{Config: doc.Config.Digest}
		for _, l := range doc.Layers {
			h := cache[l.Digest]
			if h == "" {
				h, e = layerDiff2230(files, blobs[l.Digest])
				must(e)
				cache[l.Digest] = h
				decoded++
			}
			a.Layers = append(a.Layers, l.Digest)
			a.Diffs = append(a.Diffs, h)
		}
		must(diffCheck2230(cfg.RootFS.DiffIDs, a.Diffs))
		a.Chain = chain2230(a.Diffs)
		actual[digest] = a
		if !reflect.DeepEqual(a, w) {
			t.Fatal("external ordered receipt", a, w)
		}
		wrong := append([]string(nil), a.Diffs...)
		wrong[1], wrong[2] = wrong[2], wrong[1]
		if diffCheck2230(wrong, a.Diffs) == nil {
			t.Fatal("different order accepted")
		}
		t.Logf("actual manifest=%s chain=%s layers=%d exact config and DiffIDs", digest, a.Chain, len(a.Layers))
	}
	if len(actual) != 2 || decoded != 3 {
		t.Fatal("shared layer decode", len(actual), decoded)
	}
	t.Logf("actual same three layer identities across two manifests decoded once per layer; independent chain roots, native image closure=%s", d.part.Logical)
}
