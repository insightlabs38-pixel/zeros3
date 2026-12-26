package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
)

type rootReceipt1649 struct {
	kind        byte
	id          string
	gen         uint64
	commit, raw [32]byte
}

func rootInventory1649(s *Store) (out []rootReceipt1649, err error) {
	for k := byte(1); k <= 2; k++ {
		var ids []string
		if k == 1 {
			ids, err = s.Volumes()
		} else {
			ids, err = s.FileTrees()
		}
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			var gs []uint64
			if k == 1 {
				gs, err = s.VolumeGenerations(id)
			} else {
				gs, err = s.FileTreeGenerations(id)
			}
			if err != nil {
				return nil, err
			}
			for _, g := range gs {
				row := rootReceipt1649{kind: k, id: id, gen: g}
				if k == 1 {
					r, e := s.VolumeRootAt(id, g)
					if e != nil {
						return nil, e
					}
					row.commit = r.commit
					row.raw = sha256.Sum256(r.raw)
				} else {
					r, e := s.FileTreeRootAt(id, g)
					if e != nil {
						return nil, e
					}
					row.commit = r.commit
					row.raw = sha256.Sum256(r.raw)
				}
				out = append(out, row)
			}
		}
	}
	return out, nil
}
func encodeCatalog1649(rows []rootReceipt1649) []byte {
	b := binary.LittleEndian.AppendUint64(nil, uint64(len(rows)))
	for _, r := range rows {
		b = append(b, r.kind)
		u, ok := nsParseUUID(r.id)
		if !ok {
			panic("native UUID")
		}
		b = append(b, u[:]...)
		b = binary.LittleEndian.AppendUint64(b, r.gen)
		b = append(b, r.commit[:]...)
		b = append(b, r.raw[:]...)
	}
	d := sha256.Sum256(b)
	return append(b, d[:]...)
}
func decodeCatalog1649(b []byte) ([]rootReceipt1649, error) {
	if len(b) < 40 {
		return nil, fmt.Errorf("short")
	}
	body, receipt := b[:len(b)-32], b[len(b)-32:]
	d := sha256.Sum256(body)
	if !bytes.Equal(receipt, d[:]) {
		return nil, fmt.Errorf("digest")
	}
	n := binary.LittleEndian.Uint64(body)
	body = body[8:]
	if len(body)%89 != 0 || n != uint64(len(body)/89) {
		return nil, fmt.Errorf("length")
	}
	out := make([]rootReceipt1649, 0, n)
	for len(body) > 0 {
		r := rootReceipt1649{kind: body[0], id: string(nsAppendUUID(nil, body[1:17])), gen: binary.LittleEndian.Uint64(body[17:25])}
		copy(r.commit[:], body[25:57])
		copy(r.raw[:], body[57:89])
		body = body[89:]
		if r.kind < 1 || r.kind > 2 || !validSnapshotUUID(r.id) || r.gen == 0 {
			return nil, fmt.Errorf("identity")
		}
		if len(out) > 0 {
			p := out[len(out)-1]
			if p.kind > r.kind || p.kind == r.kind && (p.id > r.id || p.id == r.id && p.gen >= r.gen) {
				return nil, fmt.Errorf("sort")
			}
		}
		out = append(out, r)
	}
	return out, nil
}
func gz1649(b []byte) []byte {
	var c bytes.Buffer
	w := gzip.NewWriter(&c)
	if _, e := w.Write(b); e != nil {
		panic(e)
	}
	if e := w.Close(); e != nil {
		panic(e)
	}
	return c.Bytes()
}
func TestBacklogRootCatalog1649(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	ok(e)
	defer s.Close()
	source, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	volumes, trees := []string{}, []string{}
	for i := 0; i < 8; i++ {
		v, e := s.VolumeCreate(64<<10, VolumeGeometry{Block: 4096, Fanout: 16})
		ok(e)
		volumes = append(volumes, v.Volume)
		f, e := s.FileTreeCreate()
		ok(e)
		trees = append(trees, f.Tree)
	}
	advance := func(round int) {
		for i, id := range volumes {
			w, e := s.VolumeOpenWriter(id, 0)
			ok(e)
			x := (round*8 + i) * 1024
			_, e = w.WriteAt(source[x:x+4096], 0)
			ok(e)
			_, e = w.Commit()
			ok(e)
			ok(w.Close())
		}
		for i, id := range trees {
			w, e := s.FileTreeOpen(id, 0)
			ok(e)
			f, e := w.OpenFile("body", os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0600)
			ok(e)
			x := (round*8 + i) * 1024
			_, e = f.WriteAt(source[x:x+4096], 0)
			ok(e)
			ok(f.Close())
			_, e = w.Commit()
			ok(e)
			ok(w.Close())
		}
	}
	for i := 0; i < 16; i++ {
		advance(i)
	}
	first, e := rootInventory1649(s)
	ok(e)
	if len(first) != 272 {
		t.Fatal("initial cut", len(first))
	}
	data := encodeCatalog1649(first)
	decoded, e := decodeCatalog1649(data)
	ok(e)
	if !slices.Equal(decoded, first) {
		t.Fatal("catalog roundtrip")
	}
	for i := 0; i < 3; i++ {
		advance(16 + i)
	}
	for _, id := range volumes {
		ok(s.VolumeDeleteGeneration(id, 2))
	}
	for _, id := range trees {
		ok(s.FileTreeDeleteGeneration(id, 2))
	}
	second, e := rootInventory1649(s)
	ok(e)
	a, b := map[rootReceipt1649]bool{}, map[rootReceipt1649]bool{}
	for _, x := range first {
		a[x] = true
	}
	for _, x := range second {
		b[x] = true
	}
	var adds, dels []rootReceipt1649
	for _, x := range second {
		if !a[x] {
			adds = append(adds, x)
		}
	}
	for _, x := range first {
		if !b[x] {
			dels = append(dels, x)
		}
	}
	if len(adds) != 48 || len(dels) != 16 {
		t.Fatal("native add/drop", len(adds), len(dels))
	}
	plus, minus := encodeCatalog1649(adds), encodeCatalog1649(dels)
	// Decode the actual encoded events before applying, not the in-memory oracle.
	adds, e = decodeCatalog1649(plus)
	ok(e)
	dels, e = decodeCatalog1649(minus)
	ok(e)
	a = map[rootReceipt1649]bool{}
	for _, x := range decoded {
		a[x] = true
	}
	// A reference checkpoint + ordered receipts fold to the exact later native inventory.
	for _, x := range dels {
		delete(a, x)
	}
	for _, x := range adds {
		a[x] = true
	}
	if len(a) != len(b) {
		t.Fatal("replay coverage")
	}
	for x := range b {
		if !a[x] {
			t.Fatal("missing receipt", x)
		}
	}
	// Compare stored root bytes to table overhead; no filesystem metadata estimate.
	var rootBytes int
	for _, r := range second {
		kind := volumeKind
		if r.kind == 2 {
			kind = fileTreeKind
		}
		bytes, e := os.ReadFile(s.rootPath(kind, r.id, r.gen))
		ok(e)
		if sha256.Sum256(bytes) != r.raw {
			t.Fatal("actual root file proof")
		}
		rootBytes += len(bytes)
	}
	// Actual body and reachability are verified independently of catalog identities.
	got := make([]byte, 4096)
	for i, id := range volumes {
		rd, e := s.VolumeOpenReader(id, 0)
		ok(e)
		n, e := rd.ReadAt(got, 0)
		ok(e)
		x := (18*8 + i) * 1024
		if n != len(got) || !bytes.Equal(got, source[x:x+4096]) {
			t.Fatal("volume head body")
		}
		ok(rd.Close())
	}
	for i, id := range trees {
		rd, e := s.FileTreeOpenReader(id, 0)
		ok(e)
		f, e := rd.Open("body")
		ok(e)
		n, e := f.ReadAt(got, 0)
		ok(e)
		x := (18*8 + i) * 1024
		if n != len(got) || !bytes.Equal(got, source[x:x+4096]) {
			t.Fatal("tree head body")
		}
		ok(rd.Close())
	}
	deep, e := s.Verify(true)
	ok(e)
	if !deep.OK() {
		t.Fatal(deep.Issues)
	}
	after := encodeCatalog1649(second)
	z := gz1649(after)
	rd, e := gzip.NewReader(bytes.NewReader(z))
	ok(e)
	plain, e := io.ReadAll(rd)
	ok(e)
	ok(rd.Close())
	out, e := decodeCatalog1649(plain)
	ok(e)
	if !slices.Equal(out, second) {
		t.Fatal("compressed receipt exactness")
	}
	t.Logf("catalog1649 roots=%d->%d adds=%d deletes=%d native_root_raw=%d full=%d gzip=%d delta=%d gzip_delta=%d", len(first), len(second), len(adds), len(dels), rootBytes, len(after), len(z), len(plus)+len(minus), len(gz1649(plus))+len(gz1649(minus)))
	// A commitment catalog can distinguish an expected root missing at the
	// next observation from a root covered by a deletion receipt.
	missing := second[0]
	obs := map[rootReceipt1649]bool{}
	for _, x := range second[1:] {
		obs[x] = true
	}
	if obs[missing] || !a[missing] || a[dels[0]] {
		t.Fatal("classification")
	}
}
