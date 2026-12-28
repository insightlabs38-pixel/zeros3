package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"
)

func TestBacklogGroupedManifestPhysical2629(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	root := filepath.Join(runtime.GOROOT(), "src")
	count := 0
	type obj struct {
		key, path string
		digest    [32]byte
	}
	var files []obj
	var changes []TransactionChange
	flush := func() {
		if len(changes) > 0 {
			_, e := s.Transact(t.Context(), TransactionRequest{Version: 1, Do: changes})
			must(e)
			changes = nil
		}
	}
	e = filepath.WalkDir(root, func(path string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if count >= 4096 {
			return fs.SkipAll
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		fi, e := d.Info()
		if e != nil {
			return e
		}
		if fi.Size() < 1 || fi.Size() > 16<<10 {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		key := fmt.Sprintf("item-%04d", count)
		q := TransactionChange{Put: "s3://fixture/" + key, Base64: b, ContentType: "application/octet-stream"}
		if count%7 == 0 {
			q.Metadata = map[string]string{"source": filepath.Base(path), "label": "native-user-metadata"}
		}
		if count%11 == 0 {
			q.ContentType = "text/plain"
		}
		files = append(files, obj{key, path, sha256.Sum256(b)})
		changes = append(changes, q)
		count++
		if len(changes) >= 128 {
			flush()
		}
		return nil
	})
	must(e)
	flush()
	if count != 4096 {
		t.Fatal("actual corpus", count)
	}
	snap, e := s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	for i := 0; i < 128; i++ {
		b, e := os.ReadFile(files[i].path)
		must(e)
		_, e = s.PutObject("fixture", files[i].key, append(b, []byte("\nreplacement\n")...), "", nil)
		must(e)
	}
	s.sealSegments()
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	end, last := s.journalEnd()
	var txn transactionParts
	type item struct {
		id  string
		sha [32]byte
		raw []byte
	}
	var items []item
	var recordCharge int64
	_, seq, _, ae, e := replayJournalRange(s.journal.log, 0, end, 0, false, txn.each(func(r journalRecord) error {
		if r.recType != recordTypePutObjectRootV2 && r.recType != recordTypePutObjectRoot {
			return nil
		}
		var p journalPutPayloadV2
		var sha [32]byte
		if journalIsBinPut(r.payload) {
			sha, e = decodeJournalBinPut(r.payload, &p)
		} else {
			e = json.Unmarshal(r.payload, &p)
			if e == nil {
				sha, e = decodeHexSHA256(p.ManifestSHA256)
			}
		}
		if e != nil {
			return e
		}
		_, data, e := s.readManifestSHA(p.ManifestUUID, sha)
		if e != nil {
			return e
		}
		if sha256.Sum256(data) != sha {
			return fmt.Errorf("source manifest proof")
		}
		items = append(items, item{p.ManifestUUID, sha, data})
		if loc, ok := s.packLookup(sha); ok {
			recordCharge += int64(loc.stored) + s.newPackRecordBytes()
		} else {
			return fmt.Errorf("fixture manifest did not seal inline")
		}
		return nil
	}))
	must(e)
	must(ae)
	if seq != last || len(items) != 4224 {
		t.Fatal("actual journal coverage", seq, last, len(items))
	}
	t.Logf("native exact manifests=%d record charge=%d source journal=%d", len(items), recordCharge, end)
	type row struct {
		sum          [32]byte
		page, off, n uint32
	}
	for _, per := range []int{32, 128, 512} {
		start := time.Now()
		target, e := OpenStore(t.TempDir())
		must(e)
		b, e := target.newPackBuilder(tierHot, newCompressor(true), len(items)/per+2)
		must(e)
		var rows []row
		var pages [][32]byte
		for i := 0; i < len(items); i += per {
			group := items[i:min(i+per, len(items))]
			raw := append([]byte("ZMG1"), byte(1))
			for _, it := range group {
				rows = append(rows, row{it.sha, uint32(len(pages)), uint32(len(raw)), uint32(len(it.raw))})
				raw = append(raw, it.raw...)
			}
			sum := sha256.Sum256(raw)
			b.Add(sum, raw)
			pages = append(pages, sum)
		}
		slices.SortFunc(rows, func(a, b row) int { return bytes.Compare(a.sum[:], b.sum[:]) })
		directory := []byte("ZMD1")
		directory = binary.LittleEndian.AppendUint32(directory, uint32(len(pages)))
		directory = binary.LittleEndian.AppendUint32(directory, uint32(len(rows)))
		for _, x := range pages {
			directory = append(directory, x[:]...)
		}
		for _, r := range rows {
			directory = append(directory, r.sum[:]...)
			directory = binary.LittleEndian.AppendUint32(directory, r.page)
			directory = binary.LittleEndian.AppendUint32(directory, r.off)
			directory = binary.LittleEndian.AppendUint32(directory, r.n)
		}
		directorySum := sha256.Sum256(directory)
		b.Add(directorySum, directory)
		path, entries, e := b.Finish()
		must(e)
		info, e := target.publishPack(tierHot, path, entries)
		must(e)
		must(target.Close())
		target, e = OpenStore(target.root)
		must(e)
		fi, e := os.Stat(info.path)
		must(e)
		allocated := fi.Sys().(*syscall.Stat_t).Blocks * 512
		// Exact independent reopened native directory parse.
		persisted, e := target.casRead(directorySum)
		must(e)
		if sha256.Sum256(persisted) != directorySum || string(persisted[:4]) != "ZMD1" {
			t.Fatal("directory proof")
		}
		pc, rc := int(binary.LittleEndian.Uint32(persisted[4:])), int(binary.LittleEndian.Uint32(persisted[8:]))
		if pc != len(pages) || rc != len(items) || len(persisted) != 12+pc*32+rc*44 {
			t.Fatal("directory geometry")
		}
		var decodedPages [][32]byte
		for i := 0; i < pc; i++ {
			var x [32]byte
			copy(x[:], persisted[12+i*32:])
			decodedPages = append(decodedPages, x)
		}
		var decodedRows []row
		for i := 0; i < rc; i++ {
			p := persisted[12+pc*32+i*44:]
			var x row
			copy(x.sum[:], p)
			x.page, x.off, x.n = binary.LittleEndian.Uint32(p[32:]), binary.LittleEndian.Uint32(p[36:]), binary.LittleEndian.Uint32(p[40:])
			if int(x.page) >= pc || x.off < 5 || x.n == 0 || i > 0 && bytes.Compare(decodedRows[i-1].sum[:], x.sum[:]) >= 0 {
				t.Fatal("directory row shape")
			}
			decodedRows = append(decodedRows, x)
		}
		elapsed := time.Since(start)
		t.Logf("group=%d actual page records=%d directory raw=%d native group+directory pack length=%d allocated=%d incumbent manifest record charge=%d build+reopen=%s", per, len(pages), len(persisted), fi.Size(), allocated, recordCharge, elapsed)
		orders := []struct {
			name    string
			indices []int
		}{{"sequential", nil}, {"random", nil}}
		for i := range items {
			orders[0].indices = append(orders[0].indices, i)
		}
		orders[1].indices = slices.Clone(orders[0].indices)
		rng := rand.New(rand.NewSource(2629))
		rng.Shuffle(len(items), func(i, j int) {
			orders[1].indices[i], orders[1].indices[j] = orders[1].indices[j], orders[1].indices[i]
		})
		for _, order := range orders {
			for _, mode := range []string{"native", "group"} {
				var reads, logical, stored int64
				type held struct {
					id   [32]byte
					data []byte
				}
				var cache []held
				start := time.Now()
				for _, i := range order.indices {
					it := items[i]
					var data []byte
					if mode == "native" {
						data, e = s.loadManifestBytes(it.id, it.sha)
						must(e)
						loc, ok := s.packLookup(it.sha)
						if !ok {
							t.Fatal("native inline absent")
						}
						reads++
						logical += int64(loc.logical)
						stored += int64(loc.stored)
					} else {
						index, ok := slices.BinarySearchFunc(decodedRows, it.sha, func(a row, b [32]byte) int { return bytes.Compare(a.sum[:], b[:]) })
						if !ok {
							t.Fatal("manifest missing from group directory")
						}
						r := decodedRows[index]
						id := decodedPages[r.page]
						var page []byte
						if j := slices.IndexFunc(cache, func(h held) bool { return h.id == id }); j >= 0 {
							h := cache[j]
							cache = append(slices.Delete(cache, j, j+1), h)
							page = h.data
						} else {
							page, e = target.casRead(id)
							must(e)
							if sha256.Sum256(page) != id || string(page[:5]) != "ZMG1\x01" {
								t.Fatal("page proof")
							}
							if len(cache) == 4 {
								cache = slices.Delete(cache, 0, 1)
							}
							cache = append(cache, held{id, page})
							loc, ok := target.packLookup(id)
							if !ok {
								t.Fatal("native group locator")
							}
							reads++
							logical += int64(loc.logical)
							stored += int64(loc.stored)
						}
						if uint64(r.off)+uint64(r.n) > uint64(len(page)) {
							t.Fatal("page extent")
						}
						data = page[r.off : r.off+r.n]
					}
					if sha256.Sum256(data) != it.sha || !bytes.Equal(data, it.raw) {
						t.Fatal("canonical manifest mismatch")
					}
					_, e = s.wholeManifest(data)
					must(e)
				}
				t.Logf("group=%d order=%s arm=%s exact manifests=%d selected record requests=%d logical bytes=%d stored bytes=%d wall=%s", per, order.name, mode, len(items), reads, logical, stored, time.Since(start))
			}
		}
		must(target.Close())
	}
	for _, i := range []int{0, 127, 128, 4095} {
		f, e := s.SnapshotOpenFile(snap.SnapshotID, files[i].key)
		must(e)
		b, e := io.ReadAll(io.NewSectionReader(f, 0, f.Size))
		must(e)
		if sha256.Sum256(b) != files[i].digest {
			t.Fatal("retained snapshot")
		}
	}
	verdict, e := s.Verify(true)
	must(e)
	if !verdict.OK() {
		t.Fatal(verdict.Issues)
	}
}
