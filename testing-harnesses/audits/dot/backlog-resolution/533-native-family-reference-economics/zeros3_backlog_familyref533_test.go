package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type family533Member struct {
	name string
	sum  [32]byte
	ids  [][32]byte
}
type family533Price struct {
	size, pageBytes int64
	relative, pages int
}

func family533Pack(t *testing.T, batch []compactCandidate, data map[[32]byte][]byte, ref *packRefEnc) family533Price {
	t.Helper()
	c := newPackCompressor()
	c.static = packStaticRecords
	c.num = packNumeric
	c.ref = ref
	type row struct {
		id [32]byte
		n  int
		z  []byte
		k  byte
	}
	var rows []row
	var p family533Price
	for _, x := range batch {
		b := data[x.sum]
		z, k := c.encode(b)
		if isRelRecord(k) {
			p.relative++
		}
		rows = append(rows, row{x.sum, len(b), bytes.Clone(z), k})
	}
	if p.relative == 0 {
		ref = nil
	}
	dir, e := os.MkdirTemp("", "zs-family533-proof-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(dir)
	s, e := OpenStore(dir)
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	b, e := s.newPackBuilder(tierWarm, nil, len(rows))
	if e != nil {
		t.Fatal(e)
	}
	if ref != nil {
		for i, z := range ref.pages {
			n := min(refPage2Size, len(ref.data)-i*refPage2Size)
			plain, e := decodeRefRecord(packCodecRefPage2, z, uint32(n), ref.sums[i])
			if e != nil || !bytes.Equal(plain, ref.data[i*refPage2Size:i*refPage2Size+n]) {
				t.Fatal("native reference page proof", e)
			}
			b.addEncoded(ref.sums[i], n, z, packCodecRefPage2)
			p.pageBytes += int64(len(z))
			p.pages++
		}
		if ref.ctx != nil {
			n := len(ref.ctx.data)
			plain, e := decodeRefRecord(packCodecRefCtx, ref.ctxZ, uint32(n), ref.ctxSum)
			if e != nil || !bytes.Equal(plain, ref.ctx.data) {
				t.Fatal("native reference context proof", e)
			}
			b.addEncoded(ref.ctxSum, n, ref.ctxZ, packCodecRefCtx)
			p.pageBytes += int64(len(ref.ctxZ))
			p.pages++
		}
	}
	for _, r := range rows {
		b.addEncoded(r.id, r.n, r.z, r.k)
	}
	path, es, e := b.Finish()
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierWarm, path, es)
	if e != nil {
		t.Fatal(e)
	}
	p.size = info.size
	p.pageBytes += int64(p.pages) * info.recordBytes()
	for _, x := range batch {
		got, e := s.casReadExcluding(x.sum, nil)
		if e != nil || !bytes.Equal(got, data[x.sum]) {
			t.Fatal("native complete record", e)
		}
	}
	return p
}
func TestBacklogFamilyRef533(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	all := map[[32]byte][]byte{}
	var batch []compactCandidate
	var members []family533Member
	add := func(name string, b []byte) {
		m := family533Member{name: name, sum: sha256.Sum256(b)}
		ch := newCDCChunker(bytes.NewReader(b))
		defer ch.release()
		for {
			v, e := ch.nextView()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			id := sha256.Sum256(v)
			m.ids = append(m.ids, id)
			if _, ok := all[id]; ok {
				continue
			}
			all[id] = bytes.Clone(v)
			if _, e = s.casWriteSum(id, v); e != nil {
				t.Fatal(e)
			}
			batch = append(batch, compactCandidate{sum: id, size: int64(len(v))})
		}
		members = append(members, m)
	}
	for _, v := range []string{"3.9.10", "4.0.8", "4.3.2", "4.3.3"} {
		f, e := os.Open(filepath.Join("/tmp/zs-ts528-corpus", v+".tgz"))
		if e != nil {
			t.Fatal(e)
		}
		g, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		r := tar.NewReader(g)
		n := 0
		for {
			h, e := r.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				t.Fatal(e)
			}
			if (h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeRegA) || !strings.HasPrefix(h.Name, "package/lib/") {
				continue
			}
			if !strings.HasSuffix(h.Name, ".d.ts") && h.Name != "package/lib/tsc.js" {
				continue
			}
			b, e := io.ReadAll(r)
			if e != nil || int64(len(b)) != h.Size {
				t.Fatal("actual member", e)
			}
			add(v+"/"+h.Name, b)
			n++
		}
		if _, e = io.Copy(io.Discard, g); e != nil {
			t.Fatal(e)
		}
		g.Close()
		f.Close()
		t.Logf("actual_version=%s complete_selected_members=%d", v, n)
	}
	b, e := os.ReadFile(filepath.Join(root, "elf116-corpus/rg-15.1.0.elf"))
	if e != nil {
		t.Fatal(e)
	}
	add("ELF-control", b)
	var total int64
	for _, x := range batch {
		total += x.size
	}
	at := time.Now()
	groups, e := s.relatedRecords(batch, packEncoding{})
	if e != nil {
		t.Fatal(e)
	}
	t.Logf("actual_owner_groups=%d distinct_records=%d unique_logical=%d family_wall=%s", len(groups), len(batch), total, time.Since(at))
	verified := map[[32]byte]bool{}
	var independentSum, sharedSum, rawSum int64
	for gi, g := range groups {
		ps, _ := planPackBatches(g, 2<<20, 1)
		if len(ps) == 0 {
			t.Fatal("group packed nothing")
		}
		read := func(id [32]byte) ([]byte, error) {
			b, ok := all[id]
			if !ok {
				return nil, fmt.Errorf("missing owned source")
			}
			return b, nil
		}
		c := newPackCompressor()
		c.static = packStaticRecords
		c.num = packNumeric
		var groupInd, groupShared, groupRaw int64
		var anchor *packRefEnc
		anchorCharged := false
		for pi, p := range ps {
			at := time.Now()
			ref, e := choosePackReference(p, read, c, nil)
			if e != nil {
				t.Fatal(e)
			}
			ind := family533Pack(t, p, all, ref)
			raw := family533Pack(t, p, all, nil)
			groupInd += ind.size
			groupRaw += raw.size
			price := ind.size
			var alt family533Price
			// Only previously selected and paid-for context may serve a later pack.
			if anchor == nil && ref != nil && ind.relative > 0 {
				anchor = ref
				anchorCharged = true
			}
			if anchor != nil && ref != anchor && anchorCharged {
				alt = family533Pack(t, p, all, anchor)
				external := alt.size - alt.pageBytes
				if alt.relative > 0 {
					external += 32 + int64(alt.pages)*40
				}
				if external < price {
					price = external
				}
			}
			groupShared += price
			for _, x := range p {
				if verified[x.sum] {
					t.Fatal("duplicate native group record")
				}
				verified[x.sum] = true
			}
			t.Logf("group=%d pack=%d records=%d raw=%d independent=%d independent_rel=%d ref_pages=%d page_bytes=%d anchor_physical=%d anchor_rel=%d best_named_price=%d wall=%s", gi, pi, len(p), raw.size, ind.size, ind.relative, ind.pages, ind.pageBytes, alt.size, alt.relative, price, time.Since(at))
		}
		t.Logf("GROUP group=%d packs=%d raw_sum=%d independent_sum=%d causal_named_price=%d", gi, len(ps), groupRaw, groupInd, groupShared)
		independentSum += groupInd
		sharedSum += groupShared
		rawSum += groupRaw
	}
	if len(verified) != len(all) {
		t.Fatal("complete native family coverage")
	}
	for _, m := range members {
		h := sha256.New()
		for _, id := range m.ids {
			if !verified[id] {
				t.Fatal("unproved member chunk")
			}
			h.Write(all[id])
		}
		if !bytes.Equal(h.Sum(nil), m.sum[:]) {
			t.Fatal("full selected member proof", m.name)
		}
	}
	t.Logf("TOTAL members=%d distinct_records=%d raw=%d independent=%d causal_named_price=%d", len(members), len(all), rawSum, independentSum, sharedSum)
}
