package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type externalArrayFacts2836 struct {
	Dtype string `json:"dtype"`
	Files []struct {
		Path   string
		Bytes  int64
		SHA256 string
	}
	Regions map[string]ArrayNumericFacts
}

func TestBacklogNativeArrayFacts2836(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-resume/studies/2835/out/oracle.json")
	must(e)
	var oracle map[string]externalArrayFacts2836
	must(json.Unmarshal(raw, &oracle))
	base := "/tmp/zs-resume/studies/2835/fixtures"
	compare := func(name, region string, got ArrayNumericFacts, want ArrayNumericFacts) {
		t.Helper()
		if got.Finite > 0 && (got.Min == "" || got.Max == "") {
			t.Fatal("missing finite representation", name, region)
		}
		got.Min, got.Max = "", ""
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s %s native=%+v external=%+v", name, region, got, want)
		}
	}
	for _, name := range []string{"f16-big", "f32-shard", "f64-shard", "i16-weather", "i64-bits", "u64-bits", "bool-weather", "u8-weather"} {
		path := filepath.Join(base, name)
		expected := oracle[name]
		for _, entry := range expected.Files {
			p := filepath.Join(path, entry.Path)
			b, e := os.ReadFile(p)
			must(e)
			if int64(len(b)) != entry.Bytes || fmt.Sprintf("%x", sha256.Sum256(b)) != entry.SHA256 {
				t.Fatal("external producer file pin", name, entry.Path)
			}
		}
		home := t.TempDir()
		s, e := OpenStore(home)
		must(e)
		root, e := s.ArrayImportDir(t.Context(), path, "", "")
		must(e)
		for _, panel := range []struct{ name, region string }{{"whole", ""}, {"strided", "1:511:3,2:19:4"}, {"empty", "0:0,:"}} {
			start := time.Now()
			result, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", panel.region)
			must(e)
			if result.Generation != root.Generation || result.Commitment != root.Commitment || result.DataType != expected.Dtype {
				t.Fatal("actual immutable selection identity", result)
			}
			compare(name, panel.name, result.ArrayNumericFacts, expected.Regions[panel.name])
			if result.ExaminedElements+result.AnalyticalFill != result.Elements {
				t.Fatal("selected count", result)
			}
			t.Logf("%s %s exact elements=%d finite=%d analytical fill=%d stored cells=%d encoded read=%d exponent=%d wall=%s", name, panel.name, result.Elements, result.Finite, result.AnalyticalFill, result.StoredCells, result.EncodedBytes, result.NormExponent, time.Since(start))
		}
		if name == "f64-shard" {
			want, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", "1:511:3,2:19:4")
			must(e)
			cred := Credentials{AccessKeyID: "LOCAL2836", SecretAccessKey: "OwnedArrayFactsFixture"}
			srv := httptest.NewServer(NewServer(s, cred, "us-east-1"))
			cfg := syncClientConfig{Endpoint: srv.URL, Creds: cred, Region: "us-east-1", HTTPClient: srv.Client(), Out: io.Discard}
			q := url.Values{"tree": {root.Tree}, "generation": {fmt.Sprint(root.Generation)}, "region": {"1:511:3,2:19:4"}}
			resp, b, e := cfg.signAndDo(t.Context(), http.MethodGet, zeros3ArrayPrefix+"facts?"+q.Encode(), nil, nil)
			must(e)
			if resp.StatusCode != 200 {
				t.Fatal("actual signed local facts", resp.StatusCode, string(b))
			}
			var got ArrayFactsResult
			must(json.Unmarshal(b, &got))
			if !reflect.DeepEqual(*want, got) {
				t.Fatal("signed native exact result")
			}
			srv.Close()
			owner, e := s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "create", Name: "facts-owner"})
			must(e)
			_, e = s.OwnerDo(OwnerRequest{Version: ownerVersion, Op: "adopt", Owner: owner.ID, Roots: []string{"tree:" + root.Tree}})
			must(e)
			o, e := s.ownFind(owner.ID)
			must(e)
			if _, e = s.arrayOp(t.Context(), o, "GET facts", q.Encode(), nil); e != nil {
				t.Fatal("owned facts", e)
			}
			other, e := s.ArrayImportDir(t.Context(), path, "", "")
			must(e)
			q.Set("tree", other.Tree)
			if _, e = s.arrayOp(t.Context(), o, "GET facts", q.Encode(), nil); e == nil {
				t.Fatal("ordinary owner scope refused")
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, e = s.ArrayFacts(ctx, root.Tree, root.Generation, "", ""); e == nil {
			t.Fatal("cancelled facts")
		}
		must(s.Close())
		if name == "i64-bits" {
			c := exec.Command(os.Args[0], "-test.run=^TestBacklogArrayFactsCLIHelper2836$", "--", "facts", "-store", home, "-gen", fmt.Sprint(root.Generation), "-box", "1:511:3,2:19:4", root.Tree, "/")
			c.Env = append(os.Environ(), "ZERO_ARRAY_FACTS_2836=1")
			var stderr bytes.Buffer
			c.Stderr = &stderr
			b, e := c.Output()
			if e != nil {
				t.Fatalf("actual CLI: %v %s", e, stderr.String())
			}
			var got ArrayFactsResult
			must(json.Unmarshal(b, &got))
			compare(name, "CLI", got.ArrayNumericFacts, expected.Regions["strided"])
		}
	}
	// Native billion-element sparse logical array uses only two actual T5 units.
	source := "/tmp/zs-resume/studies/1937/data/t5-zstd-base"
	huge := t.TempDir()
	meta, e := os.ReadFile(filepath.Join(source, "zarr.json"))
	must(e)
	var obj map[string]any
	must(json.Unmarshal(meta, &obj))
	obj["shape"] = []int64{1 << 25, 32}
	obj["fill_value"] = 3.5
	meta, e = json.Marshal(obj)
	must(e)
	must(os.WriteFile(filepath.Join(huge, "zarr.json"), meta, 0600))
	cell, e := os.ReadFile(filepath.Join(source, "c", "0", "0"))
	must(e)
	for _, key := range []string{"0", "131071"} {
		p := filepath.Join(huge, "c", key)
		must(os.MkdirAll(p, 0700))
		must(os.WriteFile(filepath.Join(p, "0"), cell, 0600))
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	root, e := s.ArrayImportDir(t.Context(), huge, "", "")
	must(e)
	for _, p := range []struct {
		name, region string
		examined     uint64
	}{{"whole", "", 16384}, {"strided", "0:33554432:2,0:32:2", 4096}} {
		start := time.Now()
		r, e := s.ArrayFacts(t.Context(), root.Tree, root.Generation, "", p.region)
		must(e)
		compare("huge-f32", p.name, r.ArrayNumericFacts, oracle["huge-f32"].Regions[p.name])
		if r.StoredCells != 2 || r.ExaminedElements != p.examined || r.EncodedBytes != 60832 {
			t.Fatal("native sparse projection", r)
		}
		t.Logf("actual huge %s elements=%d examined=%d analytical fill=%d encoded bytes=%d wall=%s", p.name, r.Elements, r.ExaminedElements, r.AnalyticalFill, r.EncodedBytes, time.Since(start))
	}
}
func TestBacklogArrayFactsCLIHelper2836(t *testing.T) {
	if os.Getenv("ZERO_ARRAY_FACTS_2836") != "1" {
		return
	}
	for i, a := range os.Args {
		if a == "--" {
			runArray(os.Args[i+1:])
			os.Exit(0)
		}
	}
	os.Exit(97)
}
