package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBacklogNativeProjectionScopeCache4043(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	base := os.Getenv("ZS4043_SOURCE")
	var keys []string
	must(filepath.WalkDir(base, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if len(keys) >= 512 || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		if filepath.Ext(p) == ".go" {
			key, e := filepath.Rel(base, p)
			if e != nil {
				return e
			}
			keys = append(keys, filepath.ToSlash(key))
		}
		return nil
	}))
	if len(keys) != 512 {
		t.Fatal("source corpus")
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	bucket := "projection-churn"
	must(s.CreateBucket(bucket))
	scopes := []projectionScope{{bucket: bucket, prefix: "a", boundary: sha256.Sum256([]byte("scope-a"))}, {bucket: bucket, prefix: "b", boundary: sha256.Sum256([]byte("scope-b"))}, {bucket: bucket, prefix: "c", boundary: sha256.Sum256([]byte("scope-c"))}}
	put := func(scope projectionScope, k string) {
		t.Helper()
		b, e := os.ReadFile(filepath.Join(base, k))
		must(e)
		if len(b) > 4096 {
			b = b[:4096]
		}
		_, e = s.PutObject(bucket, scope.prefix+"/"+k, b, "application/octet-stream", nil)
		must(e)
	}
	for _, k := range keys {
		put(scopes[0], k)
		put(scopes[1], k)
	}
	for _, k := range keys[:32] {
		put(scopes[2], k)
	}
	p := &projectionCache{}
	current := func(scope projectionScope, want int) (*projectionCacheEntry, time.Duration) {
		t.Helper()
		p.mu.Lock()
		start := time.Now()
		e, err := p.current(s, scope)
		elapsed := time.Since(start)
		p.mu.Unlock()
		must(err)
		fresh, err := s.buildProjection(scope)
		must(err)
		if e.tree.root() != fresh.root() || e.tree.rows != want || fresh.rows != want || len(p.entries) > 2 {
			t.Fatal("fresh projection exact", scope.prefix, want)
		}
		return e, elapsed
	}
	a, _ := current(scopes[0], 512)
	b, _ := current(scopes[1], 512)
	oldA := a.tree
	oldB := b.tree
	oldToken := a.token
	aAgain, _ := current(scopes[0], 512)
	if aAgain.tree != oldA || aAgain.token != oldToken {
		t.Fatal("warm generation reuse")
	}
	c, _ := current(scopes[2], 32)
	if p.entries[scopes[1]] != nil || p.entries[scopes[0]] == nil || p.entries[scopes[2]] != c {
		t.Fatal("two scope LRU")
	}
	for _, k := range keys[16:] {
		must(s.DeleteObject(bucket, "a/"+k))
	}
	small, elapsed := current(scopes[0], 16)
	if small.tree != oldA || small.token == oldToken || len(small.tree.levels[namespaceProjectionDepth]) != 65536 {
		t.Fatal("retained same dense generation tree")
	}
	t.Logf("actual scope shrink 512→16 currentRoot=%x occupiedLeaves=%d denseLeafBytes=%d nativeCacheAdvance=%s", small.tree.root(), len(small.tree.leaves), len(small.tree.levels[namespaceProjectionDepth])*32, elapsed)
	for _, k := range keys[16:128] {
		put(scopes[0], k)
	}
	larger, elapsed := current(scopes[0], 128)
	if larger.tree != oldA {
		t.Fatal("incremental source tree")
	}
	t.Logf("actual scope regrow 16→128 occupiedLeaves=%d advance=%s", len(larger.tree.leaves), elapsed)
	b2, _ := current(scopes[1], 512)
	if b2.tree == oldB || p.entries[scopes[2]] != nil {
		t.Fatal("evicted scope rebuilt exactly")
	}
	roots := [3][32]byte{larger.tree.root(), b2.tree.root(), c.tree.root()}
	if roots[0] == roots[1] {
		t.Fatal("scope boundaries")
	}
	z, e := s.Verify(true)
	must(e)
	if !z.OK() {
		t.Fatal(z.Issues)
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	for i, scope := range scopes {
		fresh, e := s.buildProjection(scope)
		must(e)
		if fresh.root() != roots[i] {
			t.Fatal(fmt.Sprintf("reopened root scope %s", scope.prefix))
		}
	}
}
