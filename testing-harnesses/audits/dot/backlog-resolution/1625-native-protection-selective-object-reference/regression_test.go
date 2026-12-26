package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Experimental immutable manifest-receipt read, not a namespace/S3 API.
// Only accesses the protected generation and its referenced pack sets.
func TestBacklogProtectionSelective1625(t *testing.T) {
	ok := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "store")
	ok(os.Mkdir(root, 0700))
	s, e := openStoreWith(root, false, true, true)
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
	for i := 0; i < 12; i++ {
		start := i * 512 << 10
		body := src[start : start+(512<<10)]
		k := fmt.Sprintf("body/%02d", i)
		ent, e := s.PutObject("reference", k, body, "application/octet-stream", nil)
		ok(e)
		if i == 2 || i == 9 {
			targets = append(targets, target{ent, body, k})
		}
	}
	rr, e := s.reachabilityScan(false, nil)
	ok(e)
	opt := defaultCompactOptions()
	opt.TargetBytes = 512 << 10
	opt.MinBytes = 32 << 10
	opt.PackSmall = true
	cp, e := s.compactLive(rr.liveSet(), opt)
	ok(e)
	if cp.PacksWritten < 2 {
		t.Fatal("actual separate native packs", cp)
	}
	ok(s.Close())
	var domains []string
	for i := 0; i < 3; i++ {
		d := filepath.Join(dir, fmt.Sprintf("domain%d", i))
		ok(os.Mkdir(d, 0700))
		domains = append(domains, d)
	}
	ok(protectInit(root, protInitOptions{K: 2, M: 1, Domains: domains, SharedDevice: true}))
	s, e = openStoreWith(root, false, true, true)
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
	ok(s.Close())
	// Only independent named domain directories now available to the read.
	ok(os.Rename(root, filepath.Join(dir, "offline-source")))
	for _, n := range []int{3, 2} {
		p, set, e := protRestorePlaces(domains[:n], "")
		ok(e)
		source, e := openMendSource(p)
		ok(e)
		if source.g.Set != set || source.g.Seq != rep.Meta.Seq {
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
		for _, v := range source.ents {
			if v.kind != protEntPack {
				continue
			}
			id := handoffPackID(v.path)
			rd, _, es, e := protSetReadAny(id, sets, p)
			ok(e)
			idx := len(layouts)
			layouts = append(layouts, layout{rd, es})
			for _, r := range es {
				if _, seen := packIndex[r.sha]; !seen {
					packIndex[r.sha] = struct {
						at    int
						entry packEntry
					}{idx, r}
				}
			}
		}
		var indexBytes int64
		for _, l := range layouts {
			indexBytes += l.rd.read
		}
		t.Logf("select1625 domains=%d native_packs=%d rows=%d index_helper_bytes=%d open_ns=%d", n, len(layouts), len(packIndex), indexBytes, time.Since(start).Nanoseconds())
		read := func(sum [32]byte) ([]byte, error) {
			h := hex.EncodeToString(sum[:])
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
			if target.entry.seq > source.g.JournalSeq {
				t.Fatal("receipt after generation")
			}
			start := time.Now()
			var b []byte
			if ent := source.at("manifests/" + target.entry.manifestUUID + ".json"); ent != nil {
				b, e = source.bytes(ent)
				ok(e)
			} else {
				b, e = read(target.entry.manifestSHA256)
				ok(e)
			}
			if sha256.Sum256(b) != target.entry.manifestSHA256 {
				t.Fatal("immutable manifest receipt")
			}
			var m manifestV1
			if isPagedManifest(b) {
				m, _, e = expandManifest(b, true, true, nil, func(r *listRef) ([]byte, error) { return read(r.sum) }, nil)
				ok(e)
			} else {
				ok(unmarshalManifest(b, &m))
			}
			if m.ManifestUUID != target.entry.manifestUUID || m.TotalLength != target.entry.size {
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
			if !bytes.Equal(actual.Bytes(), target.body) || hex.EncodeToString(h.Sum(nil)) != m.ObjectSHA256 {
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
			t.Logf("select1625 domains=%d key=%s bytes=%d cumulative_data_helper=%d metadata_helper=%d reconstructed_rows=%d elapsed_ns=%d", n, target.key, len(target.body), helper, meta, decoded, time.Since(start).Nanoseconds())
		}
		for _, l := range layouts {
			l.rd.close()
		}
		source.r.close()
		p.close()
		dest := filepath.Join(dir, fmt.Sprintf("full-%d", n))
		restore, vr, e := protectRestore(context.Background(), domains[:n], set, dest)
		ok(e)
		if !vr.OK() {
			t.Fatal(vr.Issues)
		}
		t.Logf("select1625 full domains=%d packs=%d bytes_written=%d helper=%d elapsed_ms=%.3f", n, restore.Packs, restore.Bytes, restore.HelperBytes, restore.Ms)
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
