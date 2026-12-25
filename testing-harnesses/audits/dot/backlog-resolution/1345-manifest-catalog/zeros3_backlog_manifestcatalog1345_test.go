package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type fileRecKey1339 struct {
	sum    [32]byte
	length uint32
	kind   byte
}

func fileRec1339(a *archiveFile, i int) (fileRecKey1339, bool) {
	if i < 0 || i >= len(a.recs)/archiveRecSize {
		return fileRecKey1339{}, false
	}
	r := a.rec(i)
	return fileRecKey1339{[32]byte(r[:32]), a.recLen(i), r[36]}, true
}
func fileRecNumber1339(a *archiveFile, n int64, kind byte) (fileRecKey1339, bool) {
	i := n
	if n < 0 {
		i = int64(a.hdr.Records) - 1 - n
	} else if kind == archManifest {
		i += int64(a.content)
	}
	key, ok := fileRec1339(a, int(i))
	return key, ok && key.kind == kind
}
func targetNumbers1339(a *archiveFile) map[fileRecKey1339]int64 {
	nums := make(map[fileRecKey1339]int64)
	for i := 0; i < len(a.recs)/archiveRecSize; i++ {
		k, _ := fileRec1339(a, i)
		if k.kind != archManifest && k.kind != archChunk {
			continue
		}
		var n int64
		switch {
		case uint64(i) >= a.hdr.Records:
			n = -1 - (int64(i) - int64(a.hdr.Records))
		case k.kind == archManifest:
			n = int64(i) - int64(a.content)
		default:
			n = int64(i)
		}
		if _, ok := nums[k]; ok {
			nums[k] = 1 << 62
		} else {
			nums[k] = n
		}
	}
	return nums
}
func fileLines1339(a *archiveFile) ([]archiveFileLine, [][]byte, error) {
	var n uint64
	for _, r := range a.hdr.Roots {
		if r.Kind == "history" {
			n = r.Line
			break
		}
	}
	if n == 0 {
		return nil, nil, fmt.Errorf("missing history catalog start")
	}
	lines := make([]archiveFileLine, 0, n)
	raws := make([][]byte, 0, n)
	for i := uint64(0); i < n; i++ {
		raw, e := a.line(i)
		if e != nil {
			return nil, nil, e
		}
		var l archiveFileLine
		if e = json.Unmarshal(raw, &l); e != nil || l.T != "file" || l.N != int(i) {
			return nil, nil, fmt.Errorf("unexpected file catalog %d: %v", i, e)
		}
		lines = append(lines, l)
		raws = append(raws, bytes.Clone(raw))
	}
	return lines, raws, nil
}

func regenerateFile1345(s *Store, a *archiveFile, n int, rec int64, nums map[fileRecKey1339]int64) (archiveFileLine, error) {
	key, ok := fileRecNumber1339(a, rec, archManifest)
	if !ok {
		return archiveFileLine{}, fmt.Errorf("manifest number")
	}
	sha := key.sum
	var raw []byte
	var err error
	if rec < 0 {
		raw, _, err = s.bundles.record(sha)
	} else {
		raw, err = a.record(a.content + int(rec))
	}
	if err != nil {
		return archiveFileLine{}, err
	}
	var header manifestV1
	if isPagedManifest(raw) {
		header, _, err = decodePagedManifest(raw, false, true, nil)
	} else {
		err = unmarshalManifest(raw, &header)
	}
	if err != nil {
		return archiveFileLine{}, err
	}
	_, m, err := s.readBundleManifest(bundleManifestRef{header.ManifestUUID, sha})
	if err != nil {
		return archiveFileLine{}, err
	}
	l := archiveFileLine{T: "file", N: n, Record: rec, Size: m.TotalLength, ETag: m.ETag, Type: m.ContentType, Created: m.CreatedAt, Parts: []int64{}}
	for _, kv := range m.Metadata {
		l.Meta = append(l.Meta, [2]string{kv.Key, kv.Value})
	}
	for _, c := range m.Chunks {
		sum, err := decodeHexSHA256(c.SHA256)
		if err != nil {
			return archiveFileLine{}, err
		}
		num, ok := nums[fileRecKey1339{sum, uint32(c.Length), archChunk}]
		if !ok || num == 1<<62 {
			return archiveFileLine{}, fmt.Errorf("no exact native content number")
		}
		l.Parts = archiveRuns(l.Parts, num)
	}
	if len(m.Chunks) != 1 || m.Chunks[0].SHA256 != m.ObjectSHA256 {
		l.SHA = m.ObjectSHA256
	}
	return l, nil
}
func measureManifestCatalog1345(t *testing.T, s *Store, a *archiveFile, archiveBytes int64) {
	t.Helper()
	lines, raws, err := fileLines1339(a)
	if err != nil {
		t.Fatal(err)
	}
	nums := targetNumbers1339(a)
	var stock []byte
	for _, raw := range raws {
		stock = append(stock, raw...)
		stock = append(stock, '\n')
	}
	h := sha256.Sum256(stock)
	dir := sha256.Sum256(a.recs)
	wire := append([]byte("ZMC1"), dir[:]...)
	wire = append(wire, h[:]...)
	wire = binary.AppendUvarint(wire, uint64(len(lines)))
	at := time.Now()
	copied := 0
	for i, l := range lines {
		got, e := regenerateFile1345(s, a, i, l.Record, nums)
		if e == nil {
			if p, e := json.Marshal(got); e == nil && bytes.Equal(p, raws[i]) {
				wire = append(wire, 0)
				wire = binary.AppendVarint(wire, l.Record)
				copied++
				continue
			}
		}
		wire = append(wire, 1)
		wire = binary.AppendUvarint(wire, uint64(len(raws[i])))
		wire = append(wire, raws[i]...)
	}
	enc := time.Since(at)
	// Decode against the exact existing native target record directory.
	at = time.Now()
	p := wire
	if [32]byte(p[4:36]) != dir || [32]byte(p[36:68]) != h {
		t.Fatal("bound stream")
	}
	p = p[68:]
	n, j := binary.Uvarint(p)
	p = p[j:]
	if n != uint64(len(lines)) {
		t.Fatal("line count")
	}
	var decoded []byte
	for i := uint64(0); i < n; i++ {
		op := p[0]
		p = p[1:]
		if op == 0 {
			rec, j := binary.Varint(p)
			p = p[j:]
			l, e := regenerateFile1345(s, a, int(i), rec, nums)
			if e != nil {
				t.Fatal(e)
			}
			raw, e := json.Marshal(l)
			if e != nil {
				t.Fatal(e)
			}
			decoded = append(decoded, raw...)
		} else {
			n, j := binary.Uvarint(p)
			p = p[j:]
			decoded = append(decoded, p[:n]...)
			p = p[n:]
		}
		decoded = append(decoded, '\n')
	}
	dec := time.Since(at)
	if len(p) != 0 || !bytes.Equal(stock, decoded) || sha256.Sum256(decoded) != h {
		t.Fatal("complete exact native file stream")
	}
	for _, codec := range []uint8{archGzip, archLZMA} {
		old, new := encodeArchiveBlock(stock, codec), encodeArchiveBlock(wire, codec)
		t.Logf("manifestcatalog1345 actual_archive=%d files=%d regenerated=%d raw_stock=%d raw_candidate=%d codec=%d stored_stock=%d stored_candidate=%d encode_ms=%.3f decode_ms=%.3f", archiveBytes, len(lines), copied, len(stock), len(wire), codec, len(old.data), len(new.data), float64(enc)/float64(time.Millisecond), float64(dec)/float64(time.Millisecond))
	}
}
func TestBacklogManifestCatalog1345(t *testing.T) {
	raw, e := os.ReadFile(os.Getenv("ZEROS3_DF187_SOURCE"))
	if e != nil {
		t.Fatal(e)
	}
	dir := t.TempDir()
	s, e := OpenStore(filepath.Join(dir, "store"))
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.CreateBucket("b"); e != nil {
		t.Fatal(e)
	}
	const n = 1024
	put := func(i, v int) {
		t.Helper()
		size := 256 + i%128
		if i%257 == 0 {
			size = 512 << 10
		}
		at := (i*307 + v*17393) % (len(raw) - size)
		body := raw[at : at+size]
		end := s.beginOp()
		ing, e := s.ingestStream(bytes.NewReader(body), true, ingestOptions{size: int64(len(body))})
		if e == nil {
			_, e = s.commitIngested("b", fmt.Sprintf("team/key/%05d", i), ing, "application/octet-stream", map[string]string{"group": fmt.Sprintf("type-%d", i%7)}, putCondition{})
		}
		end()
		if e != nil {
			t.Fatal(e)
		}
	}
	for v := 0; v < 3; v++ {
		for i := 0; i < n; i++ {
			put(i, v)
		}
	}
	archive := func(label string, bases *Store) (string, ArchiveStats, *scopeState) {
		t.Helper()
		roots, e := s.archiveSelect(false, nil, []string{"s3://b/team"})
		if e != nil {
			t.Fatal(e)
		}
		var x *scopeState
		for _, r := range roots {
			if r.Kind == "history" {
				x = r.scope
			}
		}
		if x == nil {
			t.Fatal("native scope root missing")
		}
		path := filepath.Join(dir, label+".zarc")
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		st, e := writeArchive(s, bases, roots, f, archiveOptions{codec: archGzip})
		if ce := f.Close(); e == nil {
			e = ce
		}
		if e != nil {
			t.Fatal(e)
		}
		return path, st, x
	}
	basePath, baseStats, baseNative := archive("base", nil)
	bases, e := openBundles([]string{basePath}, true)
	if e != nil {
		t.Fatal(e)
	}
	defer closeBundles(bases)
	base, e := bases.bundles.scope(baseNative.id)
	if e != nil || base.state != baseNative.state || !reflect.DeepEqual(base.rows, baseNative.rows) {
		t.Fatal("native base history", e)
	}
	t.Logf("manifestcatalog1345 base actual archive=%d rows=%d current=%d state=%s", baseStats.ArchiveBytes, len(base.rows), len(base.d.Entries), base.state)
	measureManifestCatalog1345(t, bases, bases.bundles.scopes[baseNative.id].a, baseStats.ArchiveBytes)

	for rep, edits := range []int{102} {
		for i := 0; i < edits; i++ {
			put((i*97+rep*31)%n, rep+3)
		}
		// Some keys disappear and others retain less history: a delta cannot
		// assume base rows are an append-only prefix.
		if rep > 0 {
			for i := 0; i < 16; i++ {
				k := fmt.Sprintf("team/key/%05d", (i*79+rep*17)%n)
				if e = s.DeleteObject("b", k); e != nil {
					t.Fatal(e)
				}
			}
			keep := 2
			pr, e := s.PlanHistoryPrune(historyPruneOptions{Bucket: "b", Prefix: "team/key/000", KeepLast: &keep})
			if e != nil {
				t.Fatal(e)
			}
			if e = s.ApplyHistoryPrune(&pr); e != nil {
				t.Fatal(e)
			}
		}
		path, stats, native := archive(fmt.Sprintf("delta%d", rep), bases)
		opened, e := openBundles([]string{basePath, path}, true)
		if e != nil {
			t.Fatal(e)
		}
		target, e := opened.bundles.scope(native.id)
		if e != nil || target.state != native.state || !reflect.DeepEqual(target.rows, native.rows) {
			closeBundles(opened)
			t.Fatal("native exact delta history", e)
		}

		measureManifestCatalog1345(t, opened, opened.bundles.scopes[native.id].a, stats.ArchiveBytes)

		if e = closeBundles(opened); e != nil {
			t.Fatal(e)
		}
		if _, e = verifyArchives([]string{basePath, path}); e != nil {
			t.Fatal("actual native archive verify", e)
		}
	}
	if v, e := s.Verify(true); e != nil || !v.OK() {
		t.Fatal("actual native source deep", e, v.Issues)
	}
}
