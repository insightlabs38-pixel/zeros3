package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type resolver2737 map[ncNumcoreID]ncNumcoreStored

func (r resolver2737) Open(_ context.Context, id ncNumcoreID) (ncNumcoreStored, error) {
	v, ok := r[id]
	if !ok {
		return v, fmt.Errorf("base absent")
	}
	return v, nil
}
func (r resolver2737) Aux(_ context.Context, id ncNumcoreID) ([]byte, error) {
	return nil, fmt.Errorf("unexpected aux")
}
func signature2737(info *authZN7Info) [32]byte {
	ts := slices.Clone(info.lay.T)
	slices.SortFunc(ts, func(a, b ncNumcoreTensor) int { return bytes.Compare([]byte(a.Name), []byte(b.Name)) })
	h := sha256.New()
	var b [8]byte
	put := func(v uint64) { binary.LittleEndian.PutUint64(b[:], v); h.Write(b[:]) }
	for _, t := range ts {
		put(uint64(len(t.Name)))
		h.Write([]byte(t.Name))
		put(uint64(t.DT))
		put(uint64(t.Len))
		put(uint64(t.Cols))
	}
	var sum [32]byte
	h.Sum(sum[:0])
	return sum
}
func TestBacklogReorderedModelFamily2737(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("same"))
	root := "/workspace/scratch/59970b1bf780/zs-pythia2736"
	files := []string{filepath.Join(root, "early-a.safetensors"), filepath.Join(root, "early-b-reverse.safetensors"), filepath.Join(root, "late-a.safetensors"), filepath.Join(root, "late-b.safetensors"), "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4168/data/t5.safetensors"}
	var originals [][]byte
	p := defaultServeOptimizePolicy()
	p.Order = "oldest"
	p.AllowDelta = true
	p.MaxBases = 2
	g := &rgGraph{s: s, pol: p}
	for i, path := range files {
		raw, e := os.ReadFile(path)
		must(e)
		originals = append(originals, raw)
		sum := sha256.Sum256(raw)
		key := fmt.Sprintf("arbitrary/%d/weights.safetensors", i)
		_, e = s.PutObject("same", key, raw, "application/octet-stream", nil)
		must(e)
		ent, e := s.lookupObject("same", key)
		must(e)
		m, e := s.readVerifiedManifest(ent.manifestUUID, ent.manifestSHA256)
		must(e)
		g.nodes = append(g.nodes, &rgNode{sha: sum, size: int64(len(raw)), live: true, obj: &authObj{sha: sum, man: m, bucket: "same", key: key, t: m.CreatedAt}})
	}
	const target = int32(1)
	old, _ := g.zn7FamilyNear(target)
	if len(old) != 0 {
		t.Fatal("actual ordered layout unexpectedly grouped target", old)
	}
	groups := map[[32]byte][]int32{}
	for i := range g.nodes {
		info := g.zn7Info(int32(i))
		if info == nil {
			t.Fatal("actual native layout", i)
		}
		key := signature2737(info)
		groups[key] = append(groups[key], int32(i))
	}
	g.zfam = map[int32][]int32{}
	for _, group := range groups {
		for _, i := range group {
			g.zfam[i] = group
		}
	}
	near, _ := g.zn7FamilyNear(target)
	if len(near) != 3 || slices.Contains(near, 4) {
		t.Fatal("exact same-schema reordered candidate group", near)
	}
	bases := g.zn7Bases(target, nil, near)
	if len(bases) == 0 || len(bases) > 2 {
		t.Fatal("actual native scoring", bases)
	}
	t.Logf("actual ordered family candidates=%d sorted exact-schema candidates=%d native selected bases=%v", len(old), len(near), bases)
	for _, bs := range [][]int32{nil, bases} {
		reader, in, cands, closeFn := g.zn7Inputs(t.Context(), target, bs)
		var encoded bytes.Buffer
		_, e := ncNumcoreEncode(t.Context(), &encoded, reader, g.zn7Info(target).lay, in, cands, nil, ncNumcoreEncOpts{Workers: 2})
		closeFn()
		must(e)
		obj, e := ncNumcoreOpenObject(bytes.NewReader(encoded.Bytes()), int64(encoded.Len()))
		must(e)
		rv := resolver2737{}
		for _, i := range bs {
			rv[ncNumcoreID(g.nodes[i].sha)] = ncNumcoreStored{Raw: bytes.NewReader(originals[i]), Lay: g.zn7Info(i).lay}
		}
		var decoded bytes.Buffer
		_, e = obj.DecodeTo(t.Context(), &decoded, rv, ncNumcoreDecOpts{Workers: 2})
		must(e)
		if !bytes.Equal(decoded.Bytes(), originals[target]) {
			t.Fatal("exact full decode")
		}
		for _, off := range []int64{0, 12345, int64(len(originals[target])) - 4096} {
			out, _, e := obj.ReadRange(t.Context(), off, 4096, rv, ncNumcoreDecOpts{Workers: 1})
			must(e)
			if !bytes.Equal(out, originals[target][off:off+4096]) {
				t.Fatal("exact range")
			}
		}
		t.Logf("actual native container bases=%v used=%d original=%d encoded=%d", bs, len(obj.Bases), len(originals[target]), encoded.Len())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
