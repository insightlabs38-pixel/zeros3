package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type fixture151 struct {
	info packInfo
	want [32]byte
}

func make151(t testing.TB, s *Store, j, rows int, mode string) fixture151 {
	t.Helper()
	width := 240 << 10
	want := byte(packCodecBlocked)
	var comp *packCompressor = &packCompressor{blockLog: 16}
	if mode == "raw" {
		width = 34 << 10
		want = packCodecRaw
		comp = nil
	}
	if mode == "short" {
		width = 2056
		want = packCodecRaw
		comp = nil
	}
	b, e := s.newPackBuilder(tierCold, comp, rows)
	if e != nil {
		t.Fatal(e)
	}
	defer b.Abort()
	src := b5Text(uint64(78892+j), width)
	if want == packCodecRaw {
		_, e = rand.New(rand.NewSource(int64(89404 + j))).Read(src)
		if e != nil {
			t.Fatal(e)
		}
	}
	for i := range rows {
		binary.LittleEndian.PutUint64(src, uint64(j)<<32|uint64(i))
		b.Add(sha256.Sum256(src), src)
	}
	path, es, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	if len(es) != rows {
		t.Fatal("not all records staged", len(es), rows)
	}
	for _, x := range es {
		if x.codec != want {
			t.Fatal("wrong fixture codec", x.codec, want)
		}
	}
	pi, e := s.publishPack(tierCold, path, es)
	if e != nil {
		t.Fatal(e)
	}
	wire, e := os.ReadFile(pi.path)
	if e != nil {
		t.Fatal(e)
	}
	return fixture151{pi, sha256.Sum256(wire)}
}

func TestMA151NativeRecall(t *testing.T) {
	r := newDF22Remote(t)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	var packs []fixture151
	var size int64
	for i := range 15 {
		v := make151(t, s, 151+i, 2+i%3, []string{"raw", "blocked", "short"}[i%3])
		packs = append(packs, v)
		size += v.info.size
	}
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = df23Offload(t, dir, r, "")
	defer s.Close()
	dry, e := s.remoteRecall(nil, false)
	if e != nil || !dry.DryRun || dry.Packs != len(packs) || dry.Bytes != size {
		t.Fatal(dry, e)
	}
	for _, pack := range packs {
		if remoteBodyAt(pack.info.path) == nil {
			t.Fatal("missing remote fixture", pack.info.id)
		}
	}
	rs, e := remoteStoreFor(dir)
	if e != nil {
		t.Fatal(e)
	}
	before := rs.snapshot()
	got, e := s.remoteRecall(nil, true)
	if e != nil || got.DryRun || got.Packs != len(packs) || got.Bytes != size {
		t.Fatal(got, e)
	}
	d := remoteStatsDelta(rs.snapshot(), before)
	for _, pack := range packs {
		pi, _, e := verifyPackFile(pack.info.path)
		wire, readErr := os.ReadFile(pack.info.path)
		if e != nil || readErr != nil || pi.id != pack.info.id || sha256.Sum256(wire) != pack.want {
			t.Fatal("local bytes changed", pack.info.id, e, readErr)
		}
		if remoteBodyAt(pack.info.path) != nil {
			t.Fatal("published path still registered remote", pack.info.id)
		}
		_, e = os.Stat(remoteSidecarPath(pack.info.path))
		if !os.IsNotExist(e) {
			t.Fatal("live sidecar not retired", e)
		}
	}
	if d.GetBytes <= 0 {
		t.Fatal("recall did not fetch remote body")
	}
	fmt.Printf("RECALL151\t%d\t%d\t%d\t%d\n", got.Packs, got.Bytes, d.Gets, d.GetBytes)
}

func TestMA151RecallRefusal(t *testing.T) {
	r := newDF22Remote(t)
	proxy := &df22Fault{upstream: r.url}
	ps := httptest.NewServer(proxy)
	defer ps.Close()
	dir := t.TempDir()
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	orig := make151(t, s, 999, 5, "blocked")
	if e = s.Close(); e != nil {
		t.Fatal(e)
	}
	s = df23Offload(t, dir, r, ps.URL)
	defer s.Close()
	stub, e := os.ReadFile(orig.info.path)
	if e != nil {
		t.Fatal(e)
	}
	side, e := os.ReadFile(remoteSidecarPath(orig.info.path))
	if e != nil {
		t.Fatal(e)
	}
	proxy.set("corrupt", 1<<20)
	remoteStores.Delete(dir)
	if _, e = s.remoteRecall([]string{orig.info.id}, true); e == nil {
		t.Fatal("recall accepted failed verification")
	}
	check := func(path string, w []byte) {
		got, e := os.ReadFile(path)
		if e != nil || !bytes.Equal(got, w) {
			t.Fatal("failed recall altered the original state", filepath.Base(path), e)
		}
	}
	check(orig.info.path, stub)
	check(remoteSidecarPath(orig.info.path), side)
	proxy.set("", 0)
	remoteStores.Delete(dir)
	if _, e = s.remoteRecall([]string{orig.info.id}, true); e != nil {
		t.Fatal(e)
	}
	local, e := os.ReadFile(orig.info.path)
	if e != nil || sha256.Sum256(local) != orig.want {
		t.Fatal("fresh recall did not reproduce original sealed bytes", e)
	}
}
