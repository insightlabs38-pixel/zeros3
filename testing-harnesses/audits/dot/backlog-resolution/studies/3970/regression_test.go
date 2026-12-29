package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestBacklogNativeMixedDirectIndexedInventory3970(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	d := t.TempDir()
	s, e := OpenStore(d)
	must(e)
	first, second := b[0:65536], b[1000000:1065536]
	a, e := s.casWrite(first)
	must(e)
	z, e := s.casWrite(second)
	must(e)
	if a == z {
		t.Fatal("source distinct")
	}
	w, e := s.fileTreeNew()
	must(e)
	op := FileTreeOp{Op: "put", Path: "/body", Chunks: []FileTreePiece{{SHA256: fmt.Sprintf("%x", a), Length: int64(len(first))}, {SHA256: fmt.Sprintf("%x", z), Length: int64(len(second))}}}
	must(w.Apply(&op))
	root, e := w.Commit()
	must(e)
	must(w.Close())
	s.sealSegments()
	for _, h := range [][32]byte{a, z} {
		if len(s.packLocs(h)) != 0 {
			t.Fatal("explicit loose reference unexpectedly packed")
		}
		x, e := s.readLoose(h)
		must(e)
		if sha256.Sum256(x) != h {
			t.Fatal("loose identity")
		}
	}
	// Actual native pack builder creates two distinct sealed packs sharing the
	// first known chunk, each with different ordinary source bytes; another
	// required chunk stays loose. No forged pack or index, no deletion.
	var published []packInfo
	for i := 0; i < 2; i++ {
		pb, e := s.newPackBuilder(tierHot, nil, 2)
		must(e)
		data := b[2000000+i*65536 : 2000000+(i+1)*65536]
		pb.addEncoded(a, len(first), first, packCodecRaw)
		pb.addEncoded(sha256.Sum256(data), len(data), data, packCodecRaw)
		path, entries, e := pb.Finish()
		must(e)
		info, e := s.publishPack(tierHot, path, entries)
		must(e)
		published = append(published, info)
	}
	if published[0].id == published[1].id {
		t.Fatal("distinct physical copies")
	}
	verify := func(phase string) {
		st := s.packSnap()
		ls := st.appendLocs(nil, a)
		if len(ls) != 2 || len(st.appendLocs(nil, z)) != 0 {
			t.Fatal("actual multiplicity", len(ls))
		}
		best, ok := st.lookup(a)
		if !ok {
			t.Fatal("indexed preferred")
		}
		var preferred int
		var sumBytes int64
		for _, v := range ls {
			if v == best {
				preferred++
			}
			p := st.packs[v.pack]
			b, e := os.ReadFile(p.path)
			must(e)
			if int64(len(b)) != p.size || p.open {
				t.Fatal("sealed identity")
			}
			body, e := st.readPacked(a, v)
			must(e)
			if sha256.Sum256(body) != a {
				t.Fatal("actual alternate copy")
			}
			sumBytes += p.size
		}
		if preferred != 1 {
			t.Fatal("preferred count")
		}
		needs, e := s.ftNeeds(root, nil)
		must(e)
		var indexed, unindexed, records int
		for _, n := range needs {
			ll := st.appendLocs(nil, n.sha)
			records += len(ll)
			if len(ll) > 0 {
				indexed++
			} else {
				unindexed++
			}
			body, _, e := s.casReadOrVirtualH(n.sha, nil)
			must(e)
			if len(body) != int(n.length) || sha256.Sum256(body) != n.sha {
				t.Fatal("root closure")
			}
		}
		if unindexed < 1 || records <= indexed {
			t.Fatal("mixed incidence")
		}
		inv, e := s.FileTreeDirectIndexedPacks(context.Background(), root.Tree, root.Gen, len(needs))
		must(e)
		if inv.NamedChunks != int64(len(needs)) || inv.IndexedChunks != int64(indexed) || inv.UnindexedChunks != int64(unindexed) || inv.Root != root.Commitment() {
			t.Fatal("mixed indexed receipt")
		}
		var counted, preferredTotal, sharedRecords, sharedPreferred int64
		for _, p := range inv.Packs {
			counted += p.IndexedRecords
			preferredTotal += p.PreferredChunks
			for _, expected := range published {
				if p.ID == expected.id && p.Tier == expected.tier.String() {
					if p.Open || p.Bytes != expected.size || p.IndexedRecords != 1 || p.StoredPayloadBytes != int64(len(first)) {
						t.Fatal("actual shared location")
					}
					sharedRecords += p.IndexedRecords
					sharedPreferred += p.PreferredChunks
				}
			}
		}
		if counted != int64(records) || preferredTotal != int64(indexed) || sharedRecords != 2 || sharedPreferred != 1 {
			t.Fatal("alternate/preferred accounting", counted, preferredTotal, sharedRecords, sharedPreferred)
		}

		r, e := s.FileTreeOpenReader(root.Tree, root.Gen)
		must(e)
		f, e := r.Open("/body")
		must(e)
		h := sha256.New()
		n, e := io.Copy(h, io.NewSectionReader(f, 0, f.Info.Size))
		must(e)
		must(r.Close())
		want := sha256.Sum256(append(append([]byte{}, first...), second...))
		if n != int64(len(first)+len(second)) || fmt.Sprintf("%x", h.Sum(nil)) != fmt.Sprintf("%x", want) {
			t.Fatal("full file")
		}
		t.Logf("phase=%s needs=%d indexed=%d unindexed=%d indexedRecords=%d alternateCopies=%d alternatePackBytes=%d", phase, len(needs), indexed, unindexed, records, len(ls), sumBytes)
	}
	verify("live")
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v.Issues)
	}
	must(s.Close())
	s, e = OpenStore(d)
	must(e)
	defer s.Close()
	verify("reopened")
}
