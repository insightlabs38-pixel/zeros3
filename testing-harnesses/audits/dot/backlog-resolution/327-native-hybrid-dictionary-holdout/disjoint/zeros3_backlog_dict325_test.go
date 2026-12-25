package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func d325Chunks(t *testing.T, raw []byte) ([]compactCandidate, map[[32]byte][]byte) {
	t.Helper()
	c := newCDCChunker(bytes.NewReader(raw))
	defer c.release()
	var out []compactCandidate
	payload := map[[32]byte][]byte{}
	for {
		p, e := c.nextView()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		k := sha256.Sum256(p)
		if payload[k] == nil {
			payload[k] = bytes.Clone(p)
			out = append(out, compactCandidate{sum: k, size: int64(len(p))})
		}
	}
	return out, payload
}
func TestBacklogDict325(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	old := nativeColdLocal
	nativeColdLocal = true
	defer func() { nativeColdLocal = old }()
	for _, f := range []struct{ name, path string }{
		{"cldr", "ingest84/corpus/real-cldr-crd-concat"},
		{"source", "wholetrace47/corpus/f6020da0439d4ae0cfb017bd66b943afba88cefd.go.txt"},
		{"science", "arrays108/fixtures/ersst-sst-hold-4-180.bin"},
	} {
		t.Run(f.name, func(t *testing.T) {
			raw, e := os.ReadFile(filepath.Join(root, f.path))
			if e != nil || len(raw) < 1<<20 {
				t.Fatal(e)
			}
			for _, size := range []int{1 << 20, 4 << 20, 8 << 20} {
				if size > len(raw) {
					continue
				}
				t.Run(fmt.Sprint(size), func(t *testing.T) {
					dir := t.TempDir()
					s, e := OpenStore(dir)
					if e != nil {
						t.Fatal(e)
					}
					defer s.Close()
					batch, data := d325Chunks(t, raw[:size])
					read := func(k [32]byte) ([]byte, error) {
						p, ok := data[k]
						if !ok {
							return nil, fmt.Errorf("missing exact source")
						}
						return p, nil
					}
					at := time.Now()
					p, _, e := s.stagePack(tierCold, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
					if e != nil || p == "" {
						t.Fatal("actual cold pack", e)
					}
					enc := time.Since(at)
					var dicts []packEntry
					seen := map[[32]byte]bool{}
					info, entries, e := verifyPackFileWhile(p, func(r packEntry, logical, stored []byte) bool {
						if want, ok := data[r.sha]; ok {
							if !bytes.Equal(want, logical) {
								return false
							}
							seen[r.sha] = true
						}
						if r.codec == packCodecNativeDict {
							dicts = append(dicts, r)
						}
						return true
					})
					if e != nil || len(seen) != len(batch) {
						t.Fatal("actual exact native cold pack", e, len(seen), len(batch))
					}
					// A real, unmodified parity file on the same verified dual-copy pack.
					side := filepath.Join(dir, "owned-shadow.parity")
					pr, e := makePackParity(p, side)
					if e != nil {
						t.Fatal("native parity", e)
					}
					st, e := os.Stat(side)
					if e != nil || st.Size() != packParitySize(info.size) || pr.SidecarBytes != st.Size() {
						t.Fatal("actual exact parity geometry", e, pr)
					}
					if len(dicts) == 0 {
						t.Logf("family=%s raw=%d records=%d pack=%d dict_none=true actual_parity=%d encode=%s", f.name, size, len(entries), info.size, st.Size(), enc)
						return
					}
					if len(dicts) != 2 {
						t.Fatal("expected native dictionary pair", len(dicts))
					}
					if dicts[0].off > dicts[1].off {
						dicts[0], dicts[1] = dicts[1], dicts[0]
					}
					copy := dicts[1]
					if copy.logical != dicts[0].logical+uint32(len(nativeDictCopyMagic)) {
						t.Fatal("native second copy identity")
					}
					delta := int64(copy.stored) + copy.recHdr() + packIndexEntrySize
					hyp := info.size - delta
					actualXOR := info.size + st.Size()
					hypXOR := hyp + packParitySize(hyp)
					g := protGeom{k: 8, m: 2, slice: 64 << 10, size: info.size}
					h := g
					h.size = hyp
					if !g.valid() || !h.valid() {
						t.Fatal("RS geometry")
					}
					up := func(n int64) int64 { return (n + 4095) / 4096 * 4096 }
					t.Logf("family=%s raw=%d records=%d full_pack=%d dict_logical=%d first_stored=%d second_stored=%d copy_wire=%d actual_xor_sidecar=%d protected_dual_xor=%d hypothetical_single_xor=%d add_xor_net_vs_unprotected=%d dual_RS_local_blocks=%d single_RS_local_blocks=%d add_RS_net_vs_unprotected=%d encode=%s", f.name, size, len(entries), info.size, dicts[0].logical, dicts[0].stored, copy.stored, delta, st.Size(), actualXOR, hypXOR, hypXOR-info.size, up(info.size)+g.allocated(true), up(hyp)+h.allocated(true), up(hyp)+h.allocated(true)-up(info.size), enc)
				})
			}
		})
	}
}
