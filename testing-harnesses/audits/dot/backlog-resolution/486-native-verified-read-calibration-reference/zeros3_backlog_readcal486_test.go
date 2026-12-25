package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

type cal486Row struct {
	family        string
	logical       int
	sum           [32]byte
	body, deflate []byte
}

func TestBacklogReadCal486(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	var rows []cal486Row
	for _, f := range []struct{ n, p string }{{"Go", "wholetrace47/corpus/acf2bf82de896654b4f975ba9620f85de9106e7e.go.txt"}, {"CLDR", "ingest84/corpus/real-cldr-crd-concat"}, {"ELF", "elf116-corpus/rg-15.1.0.elf"}, {"DEX", "dex111-corpus/calendar-25.dex"}} {
		raw, e := os.ReadFile(filepath.Join(root, f.p))
		if e != nil {
			t.Fatal(e)
		}
		t.Logf("source=%s sha=%x", f.p, sha256.Sum256(raw))
		for _, size := range []int{4096, 16384, 65536, 262144} {
			for i := range 6 {
				off := (i*199379 + len(raw)/3) % (len(raw) - size)
				body := bytes.Clone(raw[off : off+size])
				z := dwDcore_deflateBytes(body)
				if len(z) >= len(body) {
					t.Logf("incompressible excluded paired lane family=%s size=%d sample=%d", f.n, size, i)
					continue
				}
				rows = append(rows, cal486Row{family: f.n, logical: size, sum: sha256.Sum256(body), body: body, deflate: z})
			}
		}
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	var infos []packInfo
	var locations [2]map[[32]byte]packLoc
	for arm := range 2 {
		p, e := s.newPackBuilder(tierHot, nil, len(rows))
		if e != nil {
			t.Fatal(e)
		}
		for _, r := range rows {
			if arm == 0 {
				p.addEncoded(r.sum, r.logical, r.body, packCodecRaw)
			} else {
				p.addEncoded(r.sum, r.logical, r.deflate, packCodecDeflate)
			}
		}
		staged, entries, e := p.Finish()
		if e != nil {
			t.Fatal(e)
		}
		info, e := s.publishPack(tierHot, staged, entries)
		if e != nil {
			t.Fatal(e)
		}
		infos = append(infos, info)
		locations[arm] = map[[32]byte]packLoc{}
		for _, en := range entries {
			loc := mkLocRec(&en, uint32(arm), tierHot)
			locations[arm][en.sha] = loc.loc()
		}
	}
	st := &packState{packs: infos}
	for _, r := range rows {
		for arm := range 2 {
			payload := r.body
			codec := packCodecRaw
			if arm == 1 {
				payload = r.deflate
				codec = packCodecDeflate
			}
			b, e := decodePackPayload(codec, payload, uint32(r.logical), r.sum, nil)
			if e != nil || !bytes.Equal(r.body, b) {
				t.Fatal("exact in-memory decode", e)
			}
			b, e = st.readPacked(r.sum, locations[arm][r.sum])
			if e != nil || !bytes.Equal(r.body, b) {
				t.Fatal("exact native packed body", e)
			}
		}
	}
	for _, family := range []string{"Go", "CLDR", "ELF", "DEX"} {
		for _, size := range []int{4096, 16384, 65536, 262144} {
			var group []cal486Row
			var zbytes int
			for _, r := range rows {
				if r.family == family && r.logical == size {
					group = append(group, r)
					zbytes += len(r.deflate)
				}
			}
			if len(group) == 0 {
				t.Fatal("missing family/size", family, size)
			}
			n := max(24, (4<<20)/size)
			n = n / len(group) * len(group)
			for rep := 0; rep < 5; rep++ {
				for _, mode := range []string{"memory", "handles", "open"} {
					for _, arm := range []int{rep % 2, 1 - rep%2} {
						runtime.GC()
						var a, b runtime.MemStats
						runtime.ReadMemStats(&a)
						var h *packHandles
						if mode == "handles" {
							h = &packHandles{}
						}
						var scratch []byte
						if mode == "memory" {
							scratch = make([]byte, size)
						}
						var checksum uint64
						at := time.Now()
						for i := range n {
							r := group[i%len(group)]
							payload := r.body
							codec := packCodecRaw
							if arm == 1 {
								payload = r.deflate
								codec = packCodecDeflate
							}
							var out []byte
							var e error
							if mode == "memory" {
								out, e = decodePackPayload(codec, payload, uint32(size), r.sum, scratch)
							} else if h != nil {
								out, e = st.readPackedH(r.sum, locations[arm][r.sum], h)
							} else {
								out, e = st.readPacked(r.sum, locations[arm][r.sum])
							}
							if e != nil || len(out) != size {
								t.Fatal("valid verified read", e)
							}
							checksum += uint64(out[i%size])
						}
						elapsed := time.Since(at)
						if h != nil {
							h.close()
						}
						runtime.ReadMemStats(&b)
						var want uint64
						for i := range n {
							want += uint64(group[i%len(group)].body[i%size])
						}
						if checksum != want {
							t.Fatal("exact sequence")
						}
						t.Logf("family=%s size=%d samples=%d encoded_mean=%d mode=%s arm=%d rep=%d n=%d ns=%.2f alloc=%.2f", family, size, len(group), zbytes/len(group), mode, arm, rep, n, float64(elapsed.Nanoseconds())/float64(n), float64(b.TotalAlloc-a.TotalAlloc)/float64(n))
					}
				}
			}
		}
	}
	fmt.Sprint(infos)
}
