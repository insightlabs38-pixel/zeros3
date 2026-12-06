package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"testing"
)

func TestLR90ActualRemote(t *testing.T) {
	r := newDF22Remote(t)
	root := t.TempDir()
	s, e := OpenStore(root)
	must147(t, e)
	want := make(map[[32]byte][]byte)
	kindCount := make(map[byte]int)
	for _, c := range []struct {
		n, width int
		kind     byte
	}{
		{47, 36 << 10, packCodecRaw}, {65, 84 << 10, packCodecBlocked}, {43, 118 << 10, packCodecBlocked},
	} {
		var comp *packCompressor
		if c.kind == packCodecBlocked {
			comp = &packCompressor{blockLog: 14}
		}
		b, e := s.newPackBuilder(tierCold, comp, c.n)
		must147(t, e)
		src := b5Text(uint64(c.n), c.width)
		if c.kind == packCodecRaw {
			src = make([]byte, c.width)
			_, e = rand.New(rand.NewSource(489589)).Read(src)
			must147(t, e)
		}
		for i := range c.n {
			binary.LittleEndian.PutUint64(src, uint64(c.n)<<24|uint64(i))
			k := sha256.Sum256(src)
			want[k] = bytes.Clone(src)
			b.Add(k, src)
		}
		path, entries, e := b.Finish()
		must147(t, e)
		for _, v := range entries {
			kindCount[v.codec]++
			if v.codec != c.kind {
				t.Fatalf("unexpected codec: %d, want %d", v.codec, c.kind)
			}
		}
		_, e = s.publishPack(tierCold, path, entries)
		must147(t, e)
	}
	must147(t, s.Close())
	s = df23Offload(t, root, r, "")
	defer s.Close()
	st := s.packSnap()
	var packs, totalRows, wires int
	var kinds [3]int
	for _, pk := range st.packs {
		b := remoteBodyAt(pk.path)
		if b == nil || b.side.ReadIndexBytes == 0 {
			continue
		}
		packs++
		ri := b.readIndex(pk.path)
		if ri == nil {
			t.Fatal("no verified sidecar")
		}
		f, e := os.Open(pk.path)
		must147(t, e)
		data := make([]byte, b.side.ReadIndexBytes)
		_, e = f.ReadAt(data, packHeaderSize)
		must147(t, e)
		must147(t, f.Close())
		wires += len(data)
		n := int(binary.LittleEndian.Uint32(data[8:12]))
		totalRows += n
		lo := remoteReadIndexHeader + n*remoteReadIndexEntry
		for i := range n {
			row := data[remoteReadIndexHeader+i*remoteReadIndexEntry:]
			off := binary.LittleEndian.Uint64(row)
			w := int(binary.LittleEndian.Uint32(row[12:]))
			found, ok := ri.find(off)
			if !ok || found.kind != row[8] || found.off != off || !bytes.Equal(found.data, data[lo:lo+w]) {
				t.Fatal("wire entry differs", i)
			}
			kinds[found.kind]++
			lo += w
		}
		if lo != len(data) {
			t.Fatal("index did not tile")
		}
	}
	if packs < 3 || totalRows != len(want) || kinds[remoteReadRaw] == 0 || kinds[remoteReadTable] == 0 {
		t.Fatalf("missing authentication coverage: packs=%d kinds=%v count=%d", packs, kinds, totalRows)
	}
	rs, e := remoteStoreFor(root)
	must147(t, e)
	before := rs.snapshot()
	keys := make([][32]byte, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return bytes.Compare(keys[i][:], keys[j][:]) < 0 })
	for _, k := range keys {
		src := want[k]
		loc, ok := st.lookup(k)
		if !ok {
			t.Fatal("missing record")
		}
		b := remoteBodyAt(st.packs[loc.pack].path)
		if b == nil {
			t.Fatal("expected remote pack")
		}
		for _, start := range []int64{3, int64(len(src) - 4599)} {
			got, at, e := st.readRemoteSpan(k, loc, b, start, 4096, nil)
			must147(t, e)
			if at < 0 || at > start || at+int64(len(got)) < start+4096 || at+int64(len(got)) > int64(len(src)) || !bytes.Equal(got, src[at:at+int64(len(got))]) {
				t.Fatal("range bytes differ", start)
			}
		}
	}
	d := remoteStatsDelta(rs.snapshot(), before)
	if d.GetBytes == 0 {
		t.Fatal("expected live loopback requests")
	}
	fmt.Printf("LR90NATIVE\t%d\t%d\t%d\t%d\t%d\t%d\n", packs, totalRows, wires, kinds[remoteReadRaw], kinds[remoteReadTable], d.GetBytes)
}
