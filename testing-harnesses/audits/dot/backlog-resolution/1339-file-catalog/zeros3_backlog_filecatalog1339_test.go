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
func translateFile1339(a *archiveFile, old archiveFileLine, n int, nums map[fileRecKey1339]int64) (archiveFileLine, bool) {
	key, ok := fileRecNumber1339(a, old.Record, archManifest)
	if !ok {
		return archiveFileLine{}, false
	}
	m, ok := nums[key]
	if !ok || m == 1<<62 {
		return archiveFileLine{}, false
	}
	out := old
	out.N, out.Record, out.Parts = n, m, []int64{}
	if len(old.Parts)%2 != 0 {
		return archiveFileLine{}, false
	}
	for i := 0; i < len(old.Parts); i += 2 {
		at, count := old.Parts[i], old.Parts[i+1]
		if count < 1 || count > int64(len(a.recs)/archiveRecSize) || at < 0 && count != 1 {
			return archiveFileLine{}, false
		}
		for j := int64(0); j < count; j++ {
			k, ok := fileRecNumber1339(a, at+j, archChunk)
			if !ok {
				return archiveFileLine{}, false
			}
			v, ok := nums[k]
			if !ok || v == 1<<62 {
				return archiveFileLine{}, false
			}
			out.Parts = archiveRuns(out.Parts, v)
		}
	}
	return out, true
}
func encodeFiles1339(base, target *archiveFile, old, now []archiveFileLine, raw [][]byte) (wire, stock []byte, copied int) {
	oldIndex := make(map[fileRecKey1339]int, len(old))
	for i, l := range old {
		if k, ok := fileRecNumber1339(base, l.Record, archManifest); ok {
			oldIndex[k] = i
		}
	}
	nums := targetNumbers1339(target)
	for _, r := range raw {
		stock = append(stock, r...)
		stock = append(stock, '\n')
	}
	recSHA := sha256.Sum256(target.recs)
	want := sha256.Sum256(stock)
	wire = append([]byte("ZFC1"), base.id[:]...)
	wire = append(wire, recSHA[:]...)
	wire = append(wire, want[:]...)
	wire = binary.AppendUvarint(wire, uint64(len(now)))
	for i, l := range now {
		key, ok := fileRecNumber1339(target, l.Record, archManifest)
		at, found := oldIndex[key]
		if ok && found {
			if row, ok := translateFile1339(base, old[at], i, nums); ok {
				if p, e := json.Marshal(row); e == nil && bytes.Equal(p, raw[i]) {
					wire = append(wire, 0)
					wire = binary.AppendUvarint(wire, uint64(at))
					copied++
					continue
				}
			}
		}
		wire = append(wire, 1)
		wire = binary.AppendUvarint(wire, uint64(len(raw[i])))
		wire = append(wire, raw[i]...)
	}
	return
}
func decodeFiles1339(base, target *archiveFile, old []archiveFileLine, wire []byte, maxRows int) ([]byte, error) {
	bad := func() ([]byte, error) { return nil, fmt.Errorf("file catalog identity mismatch") }
	if len(wire) < 100 || string(wire[:4]) != "ZFC1" || [32]byte(wire[4:36]) != base.id || [32]byte(wire[36:68]) != sha256.Sum256(target.recs) {
		return bad()
	}
	want := [32]byte(wire[68:100])
	wire = wire[100:]
	take := func() (uint64, bool) {
		v, n := binary.Uvarint(wire)
		if n <= 0 {
			return 0, false
		}
		wire = wire[n:]
		return v, true
	}
	count, ok := take()
	if !ok || count > uint64(maxRows) {
		return bad()
	}
	nums := targetNumbers1339(target)
	var out []byte
	for i := uint64(0); i < count; i++ {
		if len(wire) == 0 {
			return bad()
		}
		op := wire[0]
		wire = wire[1:]
		n, ok := take()
		if !ok {
			return bad()
		}
		switch op {
		case 0:
			if n >= uint64(len(old)) {
				return bad()
			}
			l, ok := translateFile1339(base, old[n], int(i), nums)
			if !ok {
				return bad()
			}
			raw, e := json.Marshal(l)
			if e != nil {
				return nil, e
			}
			out = append(out, raw...)
		case 1:
			if n > uint64(len(wire)) {
				return bad()
			}
			out = append(out, wire[:n]...)
			wire = wire[n:]
		default:
			return bad()
		}
		out = append(out, '\n')
	}
	if len(wire) != 0 || sha256.Sum256(out) != want {
		return bad()
	}
	return out, nil
}

func TestBacklogFileCatalog1339(t *testing.T) {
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
	const n = 4096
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
	t.Logf("filecatalog1339 base actual archive=%d rows=%d current=%d state=%s", baseStats.ArchiveBytes, len(base.rows), len(base.d.Entries), base.state)
	for rep, edits := range []int{41, 410, 1638} {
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

		var a0, a1 *archiveFile
		for _, a := range opened.bundles.archives {
			for _, r := range a.hdr.Roots {
				if r.Kind == "history" {
					if r.ID == baseNative.id {
						a0 = a
					}
					if r.ID == native.id {
						a1 = a
					}
				}
			}
		}
		if a0 == nil || a1 == nil {
			t.Fatal("native file catalogs unavailable")
		}
		old, _, e := fileLines1339(a0)
		if e != nil {
			t.Fatal(e)
		}
		now, raw, e := fileLines1339(a1)
		if e != nil {
			t.Fatal(e)
		}
		start := time.Now()
		wire, stock, copied := encodeFiles1339(a0, a1, old, now, raw)
		encTime := time.Since(start)
		start = time.Now()
		decoded, e := decodeFiles1339(a0, a1, old, wire, len(now))
		decTime := time.Since(start)
		if e != nil || !bytes.Equal(stock, decoded) {
			t.Fatal("exact translated native file lines", e)
		}
		for _, codec := range []uint8{archGzip, archLZMA} {
			a, b := encodeArchiveBlock(stock, codec), encodeArchiveBlock(wire, codec)
			t.Logf("filecatalog1339 rep=%d edits=%d actual_archive=%d base_files=%d target_files=%d reused=%d stock_raw=%d delta_raw=%d codec=%d stock_stored=%d delta_stored=%d encode_ms=%.3f decode_ms=%.3f", rep, edits, stats.ArchiveBytes, len(old), len(now), copied, len(stock), len(wire), codec, len(a.data), len(b.data), float64(encTime)/float64(time.Millisecond), float64(decTime)/float64(time.Millisecond))
		}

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
