package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Experimental immutable manifest-receipt read, not a namespace/S3 API.
// Only accesses the protected generation and its referenced pack sets.
func TestBacklogProtectionReceipt1656(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := OpenStore(root)
	ok(e)
	ok(s.CreateBucket("reference"))
	src, e := os.ReadFile("/tmp/zs-base203/zeros3.go")
	ok(e)
	type target struct {
		entry *objectEntry
		body  []byte
		key   string
	}
	var targets []target
	for i := 0; i < 48; i++ {
		start := i * 128 << 10
		body := src[start : start+(128<<10)]
		k := fmt.Sprintf("body/%02d", i)
		ent, e := s.PutObject("reference", k, body, "application/octet-stream", nil)
		ok(e)
		if i == 2 || i == 37 {
			targets = append(targets, target{ent, body, k})
		}
		if i%2 == 1 {
			s.sealSegments()
		} // actual separately sealed native pack families
	}
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	opt := defaultCompactOptions()
	opt.TargetBytes = 512 << 10
	opt.MinBytes = 32 << 10
	opt.PackSmall = true
	cp, e := s.compactLive(rr.liveSet(), opt)
	ok(e)
	t.Logf("receipt1656 ordinary compact new_packs=%d", cp.PacksWritten)
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = OpenStore(root)
	ok(e)
	mark := func() (*liveSet, error) {
		r, e := s.reachabilityScan(false, nil)
		if e != nil {
			return nil, e
		}
		return r.liveSet(), nil
	}
	rep, e := s.protectSync(context.Background(), 0, mark, nil)
	ok(e)
	if rep.Meta == nil || !rep.Meta.Published || rep.Uncovered != 0 {
		t.Fatalf("actual complete protection %+v", rep)
	}
	var paths int
	for _, v := range s.protMeta.ents {
		if v.kind == protEntPack {
			paths++
		}
	}
	if paths < 2 {
		t.Fatal("actual protected pack inventory", paths)
	}
	// Capture actual native per-object pack location hints at the protected
	// cut, not invented offsets. Their receipt is supplemental: the restored
	// generation/manifest and native index/object proof stay authoritative.
	type receiptObject struct {
		UUID        string
		ManifestSHA [32]byte
		ObjectSHA   string
		Size        int64
		Seq         uint64
	}
	type receipt struct {
		Store, Set, GenerationSum string
		Seq, JournalSeq           uint64
		Hints                     map[string]string
		Objects                   map[string]receiptObject
	}
	receipt0 := receipt{Store: s.protMeta.gen.StoreID, Set: s.protMeta.gen.Set, GenerationSum: s.protMeta.gen.Sum, Seq: s.protMeta.gen.Seq, JournalSeq: s.protMeta.gen.JournalSeq, Hints: map[string]string{}, Objects: map[string]receiptObject{}}
	covered := map[string]bool{}
	for _, v := range s.protMeta.ents {
		if v.kind == protEntPack {
			covered[handoffPackID(v.path)] = true
		}
	}
	st := s.packSnap()
	hint := func(sum [32]byte, n int64) {
		if loc, yes := packPrimary(s, st, nil, sum, n); yes && int(loc.pack) < len(st.packs) && covered[st.packs[loc.pack].id] {
			receipt0.Hints[hex.EncodeToString(sum[:])] = st.packs[loc.pack].id
		}
	}
	for _, target := range targets {
		_, m, e := s.HeadObject("reference", target.key)
		ok(e)
		_, raw, e := s.readManifestSHA(target.entry.manifestUUID, target.entry.manifestSHA256)
		ok(e)
		receipt0.Objects[target.key] = receiptObject{UUID: target.entry.manifestUUID, ManifestSHA: target.entry.manifestSHA256, ObjectSHA: m.ObjectSHA256, Size: target.entry.size, Seq: target.entry.seq}
		hint(target.entry.manifestSHA256, int64(len(raw)))
		for _, ref := range m.Chunks {
			sum, e := decodeHexSHA256(ref.SHA256)
			ok(e)
			hint(sum, ref.Length)
		}
	}
	receiptBytes, e := json.Marshal(receipt0)
	ok(e)
	receiptDigest := sha256.Sum256(receiptBytes)
	receiptPath := filepath.Join(dir, "selection-receipt.json")
	ok(os.WriteFile(receiptPath, receiptBytes, 0600))
	if len(receipt0.Hints) < 2 {
		t.Fatal("insufficient actual hints")
	}
	t.Logf("receipt1656 actual hints=%d receipt_bytes=%d source_packs=%d", len(receipt0.Hints), len(receiptBytes), len(covered))
	ok(s.Close())
	// Only independent named domain directories now available to the read.
	ok(os.Rename(root, filepath.Join(dir, "offline-source")))
	for _, n := range []int{3, 2} {
		for _, hinted := range []bool{false, true} {
			p, set, e := protRestorePlaces(domains[:n], "")
			ok(e)
			source, e := openMendSource(p)
			ok(e)
			raw, e := os.ReadFile(receiptPath)
			ok(e)
			if sha256.Sum256(raw) != receiptDigest {
				t.Fatal("receipt bytes")
			}
			var rc receipt
			ok(json.Unmarshal(raw, &rc))
			if source.g.Set != set || source.g.Seq != rep.Meta.Seq || rc.Set != set || rc.Seq != source.g.Seq || rc.JournalSeq != source.g.JournalSeq || rc.Store != source.g.StoreID || rc.GenerationSum != source.g.Sum {
				t.Fatal("generation identity")
			}
			sets, e := scanProtSets(p)
			ok(e)
			type layout struct {
				rd      *protReader
				entries []packEntry
			}
			var layouts []layout
			packIndex := map[[32]byte]struct {
				at    int
				entry packEntry
			}{}
			start := time.Now()
			packIDs := map[string]bool{}
			for _, v := range source.ents {
				if v.kind == protEntPack {
					packIDs[handoffPackID(v.path)] = true
				}
			}
			opened := map[string]bool{}
			openPack := func(id string) error {
				if opened[id] {
					return nil
				}
				if !packIDs[id] {
					return fmt.Errorf("not in generation")
				}
				rd, _, es, e := protSetReadAny(id, sets, p)
				if e != nil {
					return e
				}
				idx := len(layouts)
				layouts = append(layouts, layout{rd, es})
				opened[id] = true
				for _, r := range es {
					if _, seen := packIndex[r.sha]; !seen {
						packIndex[r.sha] = struct {
							at    int
							entry packEntry
						}{idx, r}
					}
				}
				return nil
			}
			if !hinted {
				for id := range packIDs {
					ok(openPack(id))
				}
			}
			var indexBytes int64
			for _, l := range layouts {
				indexBytes += l.rd.read
			}
			t.Logf("receipt1656 domains=%d hinted=%v native_packs=%d rows=%d index_helper_bytes=%d open_ns=%d", n, hinted, len(layouts), len(packIndex), indexBytes, time.Since(start).Nanoseconds())
			read := func(sum [32]byte) ([]byte, error) {
				h := hex.EncodeToString(sum[:])
				if hinted {
					if id := rc.Hints[h]; id != "" && !opened[id] {
						if e := openPack(id); e != nil {
							return nil, e
						}
					}
				}
				if row, found := packIndex[sum]; found {
					l := layouts[row.at]
					ent := row.entry
					b := make([]byte, ent.stored)
					if _, e := l.rd.ReadAt(b, int64(ent.off)); e != nil {
						return nil, e
					}
					return decodePackPayloadD(ent.codec, b, ent.logical, ent.sha, nil, fileDictFunc(l.rd, l.entries), true)
				}
				if ent := source.at(filepath.Join("chunks", h[:2], h[2:4], h)); ent != nil {
					b, e := source.bytes(ent)
					if e == nil && sha256.Sum256(b) != sum {
						return nil, fmt.Errorf("loose digest")
					}
					return b, e
				}
				return nil, os.ErrNotExist
			}
			for _, target := range targets {
				obj, exists := rc.Objects[target.key]
				if !exists || obj.Seq > source.g.JournalSeq {
					t.Fatal("receipt after generation")
				}
				start := time.Now()
				var b []byte
				if ent := source.at("manifests/" + obj.UUID + ".json"); ent != nil {
					b, e = source.bytes(ent)
					ok(e)
				} else {
					b, e = read(obj.ManifestSHA)
					ok(e)
				}
				if sha256.Sum256(b) != obj.ManifestSHA {
					t.Fatal("immutable manifest receipt")
				}
				var m manifestV1
				if isPagedManifest(b) {
					m, _, e = expandManifest(b, true, true, nil, func(r *listRef) ([]byte, error) { return read(r.sum) }, nil)
					ok(e)
				} else {
					ok(unmarshalManifest(b, &m))
				}
				if m.ManifestUUID != obj.UUID || m.TotalLength != obj.Size {
					t.Fatal("manifest identity")
				}
				h := sha256.New()
				var actual bytes.Buffer
				for _, r := range m.Chunks {
					sum, e := decodeHexSHA256(r.SHA256)
					ok(e)
					b, e := read(sum)
					ok(e)
					if int64(len(b)) != r.Length || sha256.Sum256(b) != sum {
						t.Fatal("native selected chunk proof")
					}
					h.Write(b)
					actual.Write(b)
				}
				if !bytes.Equal(actual.Bytes(), target.body) || hex.EncodeToString(h.Sum(nil)) != obj.ObjectSHA || m.ObjectSHA256 != obj.ObjectSHA {
					t.Fatal("whole object exact")
				}
				var helper, meta int64
				var decoded int
				for _, l := range layouts {
					helper += l.rd.read
					decoded += l.rd.missed
				}
				for _, r := range source.r.open {
					meta += r.read
				}
				t.Logf("receipt1656 domains=%d hinted=%v key=%s bytes=%d cumulative_data_helper=%d metadata_helper=%d reconstructed_rows=%d opened_packs=%d elapsed_ns=%d", n, hinted, target.key, len(target.body), helper, meta, decoded, len(layouts), time.Since(start).Nanoseconds())
			}
			for _, l := range layouts {
				l.rd.close()
			}
			source.r.close()
			p.close()
			if hinted && len(layouts) >= len(packIDs) {
				t.Fatal("hint did not avoid native pack opens")
			}
		}
		// Full independent verified restore once per domain shape.
		places, set, e := protRestorePlaces(domains[:n], "")
		ok(e)
		places.close()
		dest := filepath.Join(dir, fmt.Sprintf("full-%d", n))
		restore, vr, e := protectRestore(context.Background(), domains[:n], set, dest)
		ok(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		t.Logf("receipt1656 full domains=%d packs=%d bytes_written=%d helper=%d elapsed_ms=%.3f", n, restore.Packs, restore.Bytes, restore.HelperBytes, restore.Ms)
		rs, e := OpenStore(dest)
		ok(e)
		for _, x := range targets {
			_, b, e := rs.GetObject("reference", x.key)
			ok(e)
			if !bytes.Equal(b, x.body) {
				t.Fatal("restored whole oracle")
			}
		}
		ok(rs.Close())
	}
}
