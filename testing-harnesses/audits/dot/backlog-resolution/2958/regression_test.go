package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestBacklogNativeSSTRestartCache2958(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	var manifest []struct {
		Name, SHA256 string
		Bytes        int
	}
	dir := "/tmp/zs-resume/studies/1988/data"
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	must(e)
	must(json.Unmarshal(b, &manifest))
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	must(s.CreateBucket("sst"))
	for _, v := range manifest {
		body, e := os.ReadFile(filepath.Join(dir, v.Name+".sst"))
		must(e)
		if len(body) != v.Bytes || fmt.Sprintf("%x", sha256.Sum256(body)) != v.SHA256 {
			t.Fatal("source")
		}
		n, e := s.PutObject("sst", v.Name, body, "application/octet-stream", nil)
		must(e)
		m, e := s.readVerifiedManifest(n.manifestUUID, n.manifestSHA256)
		must(e)
		root, floor, e := s.repConstructAt(m, nil, nil, 0, true)
		must(e)
		must(s.publishRepRootAt(root, floor))
		env := &repEnv{Src: s.newRepSource(root.Descs, nil), Limits: repProdLimits, Cache: newRepReadCache(16 << 20)}
		rep, e := env.loadRep(root.Rep)
		must(e)
		if rep.Kind != repKindSST {
			t.Fatal("actual native SST kind", rep.Kind)
		}
		c := &repCall{Rep: rep, ID: root.Rep, env: env}
		before := env.Cache.cost
		x, e := repSCsstParsed(c)
		must(e)
		after := env.Cache.cost
		raw, e := repSCsstRaw(c)
		must(e)
		wide := repSSIndexStride(x.rec, 1)
		if x.stride != 8 || after-before != x.retained(len(raw)) {
			t.Fatalf("exact cache charge before=%d after=%d expected=%d stride=%d", before, after, x.retained(len(raw)), x.stride)
		}
		var wg sync.WaitGroup
		ch := make(chan error, 12)
		for j := 0; j < 12; j++ {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				source := s.newRepSource(root.Descs, nil)
				defer source.close()
				call := &repCall{Rep: rep, ID: root.Rep, env: &repEnv{Src: source, Limits: repProdLimits, Cache: env.Cache}}
				other, e := repSCsstParsed(call)
				if e != nil || other != x {
					ch <- fmt.Errorf("cached index mismatch %v", e)
					return
				}
				off := int64(j) * int64(len(body)-4096) / 12
				b, _, e := repSCReadSSTRange(call, off, 4096)
				if e != nil || !bytes.Equal(b, body[off:off+4096]) {
					ch <- fmt.Errorf("actual concurrent exact range %v", e)
				}
			}(j)
		}
		wg.Wait()
		close(ch)
		for e := range ch {
			t.Fatal(e)
		}
		t.Logf("%s native kind=%d blocks=%d retained wide=%d sparse=%d actual cache delta=%d", v.Name, rep.Kind, len(x.rec.Blocks), wide.retained(len(raw)), x.retained(len(raw)), after-before)
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
}
