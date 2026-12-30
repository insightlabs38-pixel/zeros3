package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeMeshoptAttributeRecipe4160(t *testing.T) {
	ctx := context.Background()
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var m []struct {
		Name, Wire, Decoded, WireSHA, DecodedSHA string
		WireBytes, DecodedBytes, Count           int64
		Stride                                   int
	}
	b, e := os.ReadFile("/tmp/zs-resume/studies/4158/out/fixture-manifest.json")
	must(e)
	must(json.Unmarshal(b, &m))
	var ref struct {
		Rows []struct {
			Name, RecipeSHA string
			RecipeBytes     int
		}
	}
	b, e = os.ReadFile("/tmp/zs-resume/studies/4159/out/result.json")
	must(e)
	must(json.Unmarshal(b, &ref))
	lookup := map[string]struct {
		sha string
		n   int
	}{}
	for _, r := range ref.Rows {
		lookup[r.Name] = struct {
			sha string
			n   int
		}{r.RecipeSHA, r.RecipeBytes}
	}
	if len(m) != 108 || len(lookup) != 108 {
		t.Fatal("actual producer inventory")
	}
	l := MeshoptAttributeRecipeLimits{WireBytes: 4 << 20, PlainBytes: 8 << 20, RecipeBytes: 4 << 20}
	var wireTotal, plainTotal, recipeTotal int64
	var analyzeNS, replayNS int64
	for i, q := range m {
		a, e := os.ReadFile(filepath.Join(os.Getenv("ZS4158_FIXTURES"), q.Wire))
		must(e)
		p, e := os.ReadFile(filepath.Join(os.Getenv("ZS4158_FIXTURES"), q.Decoded))
		must(e)
		wh, ph := sha256.Sum256(a), sha256.Sum256(p)
		if fmt.Sprintf("%x", wh) != q.WireSHA || fmt.Sprintf("%x", ph) != q.DecodedSHA {
			t.Fatal("producer bytes")
		}
		now := time.Now()
		recipe, e := EncodeExactMeshoptAttributeRecipe(ctx, bytes.NewReader(a), int64(len(a)), bytes.NewReader(p), q.Count, q.Stride, wh, ph, l)
		must(e)
		analyzeNS += time.Since(now).Nanoseconds()
		want := lookup[q.Name]
		if len(recipe) != want.n || fmt.Sprintf("%x", sha256.Sum256(recipe)) != want.sha {
			t.Fatal("independent exact recipe wire", q.Name)
		}
		var out bytes.Buffer
		now = time.Now()
		n, e := ReplayExactMeshoptAttributeRecipe(ctx, recipe, bytes.NewReader(p), &out, int64(len(a)), wh, ph, l)
		must(e)
		replayNS += time.Since(now).Nanoseconds()
		if n != int64(len(a)) || !bytes.Equal(out.Bytes(), a) {
			t.Fatal("exact original wire", q.Name)
		}
		wireTotal += int64(len(a))
		plainTotal += int64(len(p))
		recipeTotal += int64(len(recipe))
		if i == 0 {
			bad := ph
			bad[0] ^= 1
			if _, e := EncodeExactMeshoptAttributeRecipe(ctx, bytes.NewReader(a), int64(len(a)), bytes.NewReader(p), q.Count, q.Stride, wh, bad, l); e == nil {
				t.Fatal("wrong plain hash")
			}
			if _, e := ReplayExactMeshoptAttributeRecipe(ctx, recipe, bytes.NewReader(p), io.Discard, int64(len(a)), wh, bad, l); e == nil {
				t.Fatal("wrong replay plain")
			}
			if _, e := ReplayExactMeshoptAttributeRecipe(ctx, recipe[:len(recipe)-1], bytes.NewReader(p), io.Discard, int64(len(a)), wh, ph, l); e == nil {
				t.Fatal("recipe truncation")
			}
			if _, e := ReplayExactMeshoptAttributeRecipe(ctx, append(bytes.Clone(recipe), 0), bytes.NewReader(p), io.Discard, int64(len(a)), wh, ph, l); e == nil {
				t.Fatal("recipe residue")
			}
			c, cancel := context.WithCancel(ctx)
			cancel()
			if _, e := ReplayExactMeshoptAttributeRecipe(c, recipe, bytes.NewReader(p), io.Discard, int64(len(a)), wh, ph, l); e == nil {
				t.Fatal("canceled replay")
			}
			cap := l
			cap.RecipeBytes = 16
			if _, e := EncodeExactMeshoptAttributeRecipe(ctx, bytes.NewReader(a), int64(len(a)), bytes.NewReader(p), q.Count, q.Stride, wh, ph, cap); e == nil {
				t.Fatal("recipe bound")
			}
		}
	}
	t.Logf("actual original attributes=%d wireBytes=%d prefilterBytes=%d exactRecipeBytes=%d analyzeNS=%d replayNS=%d", len(m), wireTotal, plainTotal, recipeTotal, analyzeNS, replayNS)
	// Independent spec-valid noncanonical sentinel: lane0 delta1 stored via
	// sentinel spill although representable in 2 bits; exact byte replay must
	// retain that on-wire choice, not canonicalize it.
	wire := []byte{0xa0, 1, 0xc0, 0, 0, 0, 1, 0, 0, 0}
	wire = append(wire, make([]byte, 32)...)
	plain := []byte{255, 0, 0, 0}
	wh, ph := sha256.Sum256(wire), sha256.Sum256(plain)
	r, e := EncodeExactMeshoptAttributeRecipe(ctx, bytes.NewReader(wire), int64(len(wire)), bytes.NewReader(plain), 1, 4, wh, ph, l)
	must(e)
	var out bytes.Buffer
	n, e := ReplayExactMeshoptAttributeRecipe(ctx, r, bytes.NewReader(plain), &out, int64(len(wire)), wh, ph, l)
	must(e)
	if n != int64(len(wire)) || !bytes.Equal(out.Bytes(), wire) {
		t.Fatal("noncanonical choice lost")
	}
}
