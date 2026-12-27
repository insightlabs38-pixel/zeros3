package main

import (
	"bytes"
	"container/list"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"unsafe"
)

type cacheItem2045 struct {
	path   string
	ri     *remoteReadIndex
	charge int64
}
type chargeCache2045 struct {
	honest              bool
	m                   map[string]*list.Element
	q                   list.List
	used                int64
	hits, misses, reads int64
}

func charge2045(ri *remoteReadIndex) int64 {
	return ri.bytes + int64(cap(ri.entries))*int64(unsafe.Sizeof(remoteReadEntry{})) + int64(unsafe.Sizeof(*ri))
}
func (c *chargeCache2045) read(path string, body *remoteBody) (*remoteReadIndex, error) {
	if el := c.m[path]; el != nil {
		c.hits++
		c.q.MoveToBack(el)
		return el.Value.(cacheItem2045).ri, nil
	}
	c.misses++
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	buf := make([]byte, body.side.ReadIndexBytes)
	_, e = f.ReadAt(buf, packHeaderSize)
	f.Close()
	if e != nil {
		return nil, e
	}
	c.reads += int64(len(buf))
	id := sha256.Sum256(buf)
	if hex.EncodeToString(id[:]) != body.side.ReadIndexSHA256 {
		return nil, fmt.Errorf("actual sidecar index identity")
	}
	ri, e := parseRemoteReadIndex(buf)
	if e != nil {
		return nil, e
	}
	charge := ri.bytes
	if c.honest {
		charge = charge2045(ri)
	}
	c.used += charge
	c.m[path] = c.q.PushBack(cacheItem2045{path, ri, charge})
	for c.used > remoteReadIndexCacheBytes && c.q.Len() > 1 {
		el := c.q.Front()
		x := el.Value.(cacheItem2045)
		c.used -= x.charge
		delete(c.m, x.path)
		c.q.Remove(el)
	}
	return ri, nil
}
func TestBacklogReadIndexHonestCharge2045(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	paths, e := filepath.Glob("/tmp/zs-resume/studies/2042/data/*/*.tar.gz")
	must(e)
	if len(paths) != 6 {
		t.Fatal("actual source archives")
	}
	var material []byte
	for _, p := range paths {
		b, e := os.ReadFile(p)
		must(e)
		material = append(material, b...)
	}
	// Distinct actual raw 32KiB records, real native pack and verified index.
	n := 512
	builder, e := s.newPackBuilder(tierHot, nil, n)
	must(e)
	seen := map[[32]byte]bool{}
	for i := 0; i < n; i++ {
		b := material[i*32768 : (i+1)*32768]
		id := sha256.Sum256(b)
		if seen[id] {
			t.Fatal("duplicate raw record")
		}
		seen[id] = true
		builder.Add(id, b)
	}
	pack, entries, e := builder.Finish()
	must(e)
	info, actual, e := verifyPackFile(pack)
	must(e)
	if len(actual) != n {
		t.Fatal("native pack count")
	}
	f, e := os.Open(pack)
	must(e)
	ri, e := buildRemoteReadIndex(f, info.id, entries, 0)
	must(e)
	var hdr [packHeaderSize]byte
	_, e = f.ReadAt(hdr[:], 0)
	must(e)
	f.Close()
	must(os.Remove(pack))
	parsed, e := parseRemoteReadIndex(ri)
	must(e)
	id := sha256.Sum256(ri)
	body := &remoteBody{side: remoteSidecar{ID: info.id, ReadIndexBytes: int64(len(ri)), ReadIndexSHA256: hex.EncodeToString(id[:])}}
	rawN := int(remoteReadIndexCacheBytes / parsed.bytes)
	honestN := int(remoteReadIndexCacheBytes / charge2045(parsed))
	if honestN >= rawN {
		t.Fatal("actual retained charge difference")
	}
	t.Logf("actual raw index=%d parsed indexes=%d descriptors=%d honest=%d raw capacity=%d honest capacity=%d", parsed.bytes, len(parsed.entries), charge2045(parsed)-parsed.bytes, charge2045(parsed), rawN, honestN)
	v := make([]string, rawN+50)
	stub := append(hdr[:], ri...)
	dir := t.TempDir()
	for i := range v {
		v[i] = filepath.Join(dir, fmt.Sprint(i)+".pack")
		must(os.WriteFile(v[i], stub, 0600))
	}
	traces := []struct {
		name  string
		count int
		hot   bool
	}{{"below-honest", honestN * 8 / 10, false}, {"between-caps", (rawN + honestN) / 2, false}, {"above-raw", rawN + 20, false}, {"mixed-hot", rawN + 20, true}}
	for _, q := range traces {
		for _, honest := range []bool{false, true} {
			c := &chargeCache2045{honest: honest, m: map[string]*list.Element{}}
			for i := 0; i < q.count*4; i++ {
				k := i % q.count
				if q.hot && i%10 != 0 {
					k = (i * 97) % max(1, honestN/4)
				}
				a, e := c.read(v[k], body)
				must(e)
				if a == nil || a.bytes != parsed.bytes || len(a.entries) != len(parsed.entries) || !bytes.Equal(a.entries[0].data, parsed.entries[0].data) {
					t.Fatal("exact index")
				}
			}
			var actualCharge int64
			for el := c.q.Front(); el != nil; el = el.Next() {
				actualCharge += charge2045(el.Value.(cacheItem2045).ri)
			}
			if honest && actualCharge > remoteReadIndexCacheBytes && c.q.Len() > 1 {
				t.Fatal("honest cap")
			}
			t.Logf("actual trace=%s honest=%t requests=%d hits=%d misses=%d stub-bytes=%d retained=%d charged=%d raw-plus-vector=%d", q.name, honest, c.hits+c.misses, c.hits, c.misses, c.reads, c.q.Len(), c.used, actualCharge)
		}
	}
}
