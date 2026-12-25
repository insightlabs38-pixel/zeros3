package main

// Exact owner test helper declarations extracted from zeros3_df132_test.go.
import (
	"path/filepath"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

func df132Collection(seed uint64, n int) map[string][]byte {
	r := rand.New(rand.NewPCG(seed, 132))
	blocks := make([][]byte, 24)
	for i := range blocks {
		blocks[i] = b5Text(seed*1000+uint64(i), 3000+r.IntN(5000))
	}
	objs := map[string][]byte{}
	for i := range n {
		var b []byte
		for range 3 + r.IntN(5) {
			b = append(b, b5Text(r.Uint64(), 100+r.IntN(900))...)
			b = append(b, blocks[r.IntN(len(blocks))]...)
		}
		objs[fmt.Sprintf("schemas/%03d.yaml", i)] = b
	}
	return objs
}

func df132Values(objs map[string][]byte) (out [][]byte) {
	for i := range len(objs) {
		out = append(out, objs[fmt.Sprintf("schemas/%03d.yaml", i)])
	}
	return
}

func df132Reset() {
	df33ResetDicts()
	refPageCache.mu.Lock()
	clear(refPageCache.m)
	refPageCache.lru.Init()
	refPageCache.n = 0
	refPageCache.mu.Unlock()
}

func df132Pack(t *testing.T, dir string) (string, []packEntry) {
	t.Helper()
	for tr := range numTiers {
		ps, _ := filepath.Glob(filepath.Join(tierPackDir(dir, tr), "*"+packFileSuffix))
		for _, p := range ps {
			_, es, err := loadPackFile(p)
			mustOK(t, err)
			if len(es) > 0 && isRefRecord(es[0].codec) {
				return p, es
			}
		}
	}
	return "", nil
}

func df132Repack(t *testing.T, dir string, to string) {
	t.Helper()
	_, err := repackStore(dir, repackOptions{Tier: to, TargetBytes: defaultPackTargetBytes, MaxLivePercent: 100, Compress: true, Recompress: true})
	mustOK(t, err)
}

func df132Store(t *testing.T, objs map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	s, err := OpenStore(dir)
	mustOK(t, err)
	b5PutAll(t, s, objs)
	mustOK(t, s.Close())
	_, err = compactStore(dir, authCompactOpts())
	mustOK(t, err)
	df132Repack(t, dir, "")
	_, err = gcCollect(dir, true)
	mustOK(t, err)
	df132Reset()
	return dir
}

func df132Check(t *testing.T, dir string, objs map[string][]byte) {
	t.Helper()
	df132Reset()
	s, err := OpenStore(dir)
	mustOK(t, err)
	defer s.Close()
	b5CheckAll(t, s, objs)
	if vr, err := s.Verify(true); err != nil || !vr.OK() {
		t.Fatalf("verify -deep: %v %+v", err, vr.Issues)
	}
}

func df132Keys(objs map[string][]byte) (ks []string) {
	for k := range objs {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return
}

func df132Read(s *Store, sum [32]byte) error {
	_, err := s.casRead(sum)
	return err
}
