package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMA616LegacyExactParity(t *testing.T) {
	gold := os.Getenv("MA616_GOLD")
	if gold == "" {
		t.Skip("native full paired fixture required")
	}
	g1CDCSpecific(t, "cdcbaseline")
	for _, sz := range []int{256, 4096} {
		t.Run(fmt.Sprint(sz), func(t *testing.T) {
			dir := t.TempDir()
			mustOK(t, os.CopyFS(dir, os.DirFS(filepath.Join(gold, fmt.Sprint(sz)))))
			s, e := OpenStore(dir)
			mustOK(t, e)
			defer s.Close()
			p, e := loadTierPolicy(dir)
			mustOK(t, e)
			rs := p.resolver()
			old := &tierTargets{want: map[string]chunkWant{}}
			r0, e := s.computeReachabilityObserved(false, old.observer(rs))
			mustOK(t, e)
			r1, current, e := ma616Observe(s, rs)
			mustOK(t, e)
			if !r0.OK() || !r1.OK() || !reflect.DeepEqual(r0.ChunkLength, r1.ChunkLength) ||
				!reflect.DeepEqual(r0.ReferencedChunks, r1.ReferencedChunks) || len(current.raw616) != len(old.want) || r0.MultipartRootCount == 0 {
				t.Fatal("native scope fixture mismatch")
			}
			for k, w := range old.want {
				sum, ok := hexDigest(k)
				if !ok {
					t.Fatal("expected current writer lowercase")
				}
				if q, ok := current.of(sum); !ok || q != w {
					t.Fatalf("target mask %x did not match stock", sum)
				}
			}
			for _, opt := range []rebalanceOptions{{TargetBytes: defaultPackTargetBytes}, {TargetBytes: defaultPackTargetBytes, MinMisplacedPercent: 25, Compress: true}} {
				a, e := s.rebalance(r0, old, opt)
				mustOK(t, e)
				b, e := s.rebalance(r1, current, opt)
				mustOK(t, e)
				if !reflect.DeepEqual(a, b) || a.PacksTotal == 0 || a.MisplacedChunks == 0 || a.ChunksPromotedBySharing == 0 {
					t.Fatalf("native dry-run differs: stock=%+v binary=%+v", a, b)
				}
			}
		})
	}
}
func TestMA616NoncanonicalDoesNotRetarget(t *testing.T) {
	pol := tierPolicy{rules: []tierPolicyRule{{Scope: "multipart", Tier: "warm"}}}.resolver()
	old := &tierTargets{want: map[string]chunkWant{}}
	fast := &tierTargets{raw616: map[[32]byte]chunkWant{}}
	sum := sha256.Sum256([]byte("valid test row"))
	text := fmt.Sprintf("%x", sum)
	normal, upper := chunkRef{SHA256: text, Length: 14}, chunkRef{SHA256: strings.ToUpper(text), Length: 14}
	old.observer(pol)(scopeMultipart, "b", "part", []chunkRef{upper})
	fast.observer616(pol)(scopeMultipart, "b", "part", nil, []chunkRef{upper})
	if _, ok := fast.of(sum); ok {
		t.Fatal("legacy spelling moved a physical record")
	}
	old.observer(pol)(scopeSnapshot, "b", "part", []chunkRef{normal})
	fast.observer616(pol)(scopeSnapshot, "b", "part", nil, []chunkRef{normal})
	if w, ok := old.of(sum); !ok || w != fast.raw616[sum] {
		t.Fatal("invalid canonical counterpart")
	}
	tbl := newDigestTable(1)
	tbl.put(sum, normal.Length)
	rr := reachabilityResult{tbl: tbl}
	rr.materializeChunkMaps()
	var a, b RebalanceResult
	var s Store
	s.summarizeTargets(rr, old, &a)
	s.summarizeTargets(rr, fast, &b)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("legacy summary spelling lost")
	}
}
