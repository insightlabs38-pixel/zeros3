package main

import (
	"bytes"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestBacklogMultiDictionaryCold2687(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	goRaw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	var py bytes.Buffer
	must(filepath.WalkDir("/opt/codex/runtimes/codex-primary-runtime/dependencies/python/lib/python3.12", func(p string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if py.Len() > 3<<20 {
			return filepath.SkipAll
		}
		if d.Type().IsRegular() && filepath.Ext(p) == ".py" {
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			py.Write(b)
		}
		return nil
	}))
	if py.Len() < 2<<20 {
		t.Fatal("actual Python corpus")
	}
	raws := [][]byte{goRaw, py.Bytes()}
	const n = 12
	const size = 128 << 10
	type item struct {
		k    string
		data []byte
		sum  [32]byte
	}
	var families [][]item
	var dicts []*packDict
	for f, raw := range raws {
		var items []item
		var candidates []compactCandidate
		for j := 0; j < n; j++ {
			at := j * size
			v := raw[at : at+size]
			sum := sha256.Sum256(v)
			items = append(items, item{fmt.Sprintf("family%d/%02d", f, j), v, sum})
			candidates = append(candidates, compactCandidate{sum: sum})
		}
		d := newNativeDict(raw[:32<<10], candidates)
		if d == nil {
			t.Fatal("actual explicit dictionary absent", f)
		}
		dicts = append(dicts, d)
		families = append(families, items)
	}
	if dicts[0].sha == dicts[1].sha {
		t.Fatal("dictionary identities equal")
	}
	publish := func(s *Store, items []item) {
		for _, it := range items {
			md := md5.Sum(it.data)
			m := buildManifestV1FromRefs([]chunkRef{{SHA256: hex.EncodeToString(it.sum[:]), Length: int64(len(it.data))}}, int64(len(it.data)), it.sum, hex.EncodeToString(md[:]), "application/octet-stream", nil)
			_, _, e := s.publish(publicationIntent{bucket: "fixture", key: it.k, man: m})
			must(e)
		}
	}
	type nativeRecord struct {
		entry   packEntry
		payload []byte
	}
	var records []nativeRecord
	var separateBytes, sepAlloc int64
	sepRoot := t.TempDir()
	s, e := OpenStore(sepRoot)
	must(e)
	must(s.CreateBucket("fixture"))
	for i, items := range families {
		d := dicts[i]
		comp := newPackCompressor()
		comp.native, comp.blockLog, comp.blk = true, 16, d
		b, e := s.newPackBuilder(tierCold, nil, len(items)+2)
		must(e)
		b.addEncoded(d.sha, len(d.data), d.stream, packCodecNativeDict)
		native := 0
		for _, it := range items {
			payload, ok := comp.encodeNative(it.data)
			if ok {
				b.addEncoded(it.sum, len(it.data), payload, packCodecNative)
				native++
			} else {
				b.addEncoded(it.sum, len(it.data), it.data, packCodecRaw)
			}
		}
		if native == 0 {
			t.Fatal("no actual native context-coded records", i)
		}
		cp := append([]byte(nativeDictCopyMagic), d.stream...)
		b.addEncoded(d.copySHA, len(nativeDictCopyMagic)+len(d.data), cp, packCodecNativeDict)
		path, entries, e := b.Finish()
		must(e)
		_, _, e = verifyPackFile(path)
		must(e)
		f, e := os.Open(path)
		must(e)
		fi, e := f.Stat()
		must(e)
		separateBytes += fi.Size()
		sepAlloc += allocatedBytes(path)
		for _, entry := range entries {
			payload := make([]byte, entry.stored)
			_, e = f.ReadAt(payload, int64(entry.off))
			must(e)
			records = append(records, nativeRecord{entry, payload})
		}
		must(f.Close())
		_, e = s.publishPack(tierCold, path, entries)
		must(e)
		publish(s, items)
		t.Logf("separate actual family=%d dictionary=%x native data records=%d", i, d.sha, native)
	}
	check := func(store *Store, remaining func(item) bool) {
		t.Helper()
		for _, items := range families {
			for _, it := range items {
				if !remaining(it) {
					continue
				}
				_, v, e := store.GetObject("fixture", it.k)
				must(e)
				if !bytes.Equal(v, it.data) {
					t.Fatal("exact actual object", it.k)
				}
			}
		}
		v, e := store.Verify(true)
		must(e)
		if !v.OK() {
			t.Fatal(v.Issues)
		}
	}
	all := func(item) bool { return true }
	check(s, all)
	must(s.Close())
	root := t.TempDir()
	s, e = OpenStore(root)
	must(e)
	must(s.CreateBucket("fixture"))
	b, e := s.newPackBuilder(tierCold, nil, len(records))
	must(e)
	for _, rec := range records {
		b.addEncoded(rec.entry.sha, int(rec.entry.logical), rec.payload, rec.entry.codec)
	}
	rawData := goRaw[2<<20 : (2<<20)+size]
	rawItem := item{"raw-independent", rawData, sha256.Sum256(rawData)}
	b.addEncoded(rawItem.sum, len(rawItem.data), rawItem.data, packCodecRaw)
	aloneData := goRaw[(3 << 20) : (3<<20)+size]
	aloneItem := item{"no-context", aloneData, sha256.Sum256(aloneData)}
	alone := newPackCompressor()
	alone.native, alone.blockLog = true, 16
	alonePayload, ok := alone.encodeNative(aloneItem.data)
	if !ok {
		t.Fatal("actual dictionaryless native payload unavailable")
	}
	b.addEncoded(aloneItem.sum, len(aloneItem.data), alonePayload, packCodecNative)
	path, entries, e := b.Finish()
	must(e)
	info, verified, e := verifyPackFile(path)
	must(e)
	if info.dicts != 4 || len(verified) != len(records)+2 {
		t.Fatal("existing-format multi-context layout", info.dicts, len(verified))
	}
	liveMap := make(map[string]bool)
	payloads := make(map[[32]byte][]byte)
	for _, items := range families {
		for _, it := range items {
			liveMap[hex.EncodeToString(it.sum[:])] = true
			payloads[it.sum] = it.data
		}
	}
	liveMap[hex.EncodeToString(rawItem.sum[:])] = true
	liveMap[hex.EncodeToString(aloneItem.sum[:])] = true
	cc := newColdCarry([]packUsage{{idx: 0, tier: tierCold}}, map[int32][]packEntry{0: entries}, map[int32]string{0: path}, liveSetFromMap(liveMap), nil, true, false)
	defer cc.close()
	classified := 0
	for f, items := range families {
		var group []compactCandidate
		matches := 0
		for _, it := range items {
			r, ok := cc.recs[it.sum]
			if !ok {
				t.Fatal("actual carrier omitted", it.k)
			}
			if r.dict == dicts[f].sha {
				matches++
			}
			group = append(group, compactCandidate{sum: it.sum, size: int64(len(it.data))})
		}
		classified += matches
		chosen, ok := cc.keepDict(group, func(sum [32]byte) ([]byte, error) {
			v, ok := payloads[sum]
			if !ok {
				return nil, fmt.Errorf("missing fixture")
			}
			return v, nil
		})
		kept := ok && chosen != nil && chosen.sha == dicts[f].sha
		transported := 0
		if kept {
			for _, it := range items {
				_, n, codec, ok := cc.transport(it.sum, chosen, 16)
				if ok && n == len(it.data) && codec == packCodecNative {
					transported++
				}
			}
		}
		if !kept || transported != len(items) {
			t.Fatal("exact context transport", f, kept, transported)
		}
		t.Logf("actual family=%d classified=%d/%d keep exact own dictionary=%t transported=%d", f, matches, len(items), kept, transported)
	}
	t.Logf("actual native combined carrier classified=%d/24 contexts=%d", classified, len(cc.dicts))
	if classified != 24 || len(cc.dicts) != 3 {
		t.Fatal("exact native context classification", classified, len(cc.dicts))
	}

	if _, ok := cc.recs[rawItem.sum]; ok {
		t.Fatal("raw falsely assigned context")
	}
	if r, ok := cc.recs[aloneItem.sum]; !ok || r.dict != ([32]byte{}) {
		t.Fatal("dictionaryless record classified incorrectly")
	}
	if _, n, c, ok := cc.transport(aloneItem.sum, nil, 16); !ok || n != len(aloneItem.data) || c != packCodecNative {
		t.Fatal("exact dictionaryless transport")
	}
	for _, items := range families {
		delete(liveMap, hex.EncodeToString(items[0].sum[:]))
	}
	delete(liveMap, hex.EncodeToString(rawItem.sum[:]))
	dead := newColdCarry([]packUsage{{idx: 0, tier: tierCold}}, map[int32][]packEntry{0: entries}, map[int32]string{0: path}, liveSetFromMap(liveMap), nil, true, false)
	defer dead.close()
	for f, items := range families {
		key := dicts[f].sha
		if len(dead.dead[key]) != 1 || dead.dead[key][0].e.sha != items[0].sum || dead.liveLogical[key] != int64((n-1)*size) || dead.srcLogical[key] != int64(n*size) {
			t.Fatal("exact context-specific native dead/live counts", f, len(dead.dead[key]), dead.liveLogical[key], dead.srcLogical[key])
		}
	}
	dead.close()
	dead.files = nil
	t.Logf("actual mixed raw ordinary fallback, dictionaryless native exact transport, both context-specific dead/live counts exact")
	cc.close()
	cc.files = nil
	combinedAlloc := allocatedBytes(path)
	combinedSize := info.size
	_, e = s.publishPack(tierCold, path, entries)
	must(e)
	for _, items := range families {
		publish(s, items)
	}
	publish(s, []item{rawItem, aloneItem})
	check(s, all)
	must(s.Close())
	s, e = OpenStore(root)
	must(e)
	check(s, all)
	for _, it := range []item{rawItem, aloneItem} {
		_, v, e := s.GetObject("fixture", it.k)
		must(e)
		if !bytes.Equal(v, it.data) {
			t.Fatal(it.k)
		}
	}
	must(s.Close())
	t.Logf("actual two-dictionary existing native pack separate bytes=%d alloc=%d combined bytes=%d alloc=%d exact all24 records and4 dictionary copies", separateBytes, sepAlloc, combinedSize, combinedAlloc)
}
