package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

type ot357Item struct {
	key             string
	body, man       []byte
	bodySHA, manSHA [32]byte
}

func ot357Fixture(t *testing.T, root, family string) []ot357Item {
	t.Helper()
	var out []ot357Item
	add := func(k string, b []byte) {
		if len(b) > 0 && len(b) <= 12<<10 {
			out = append(out, ot357Item{key: k, body: b, bodySHA: sha256.Sum256(b)})
		}
	}
	if family == "cldr" {
		dir := filepath.Join(root, "ref72-structured/cldr-numbers")
		e := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				return nil
			}
			fi, e := d.Info()
			if e != nil {
				return e
			}
			if fi.Size() > 12<<10 {
				return nil
			}
			b, e := os.ReadFile(p)
			if e != nil {
				return e
			}
			k, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			add(k, b)
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	} else {
		dir := filepath.Join(root, "reference51/corpus/ctl-wheels")
		e := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() || !strings.HasSuffix(p, ".whl") {
				return nil
			}
			rel, e := filepath.Rel(dir, p)
			if e != nil {
				return e
			}
			z, e := zip.OpenReader(p)
			if e != nil {
				return e
			}
			defer z.Close()
			for _, f := range z.File {
				if f.FileInfo().IsDir() || f.UncompressedSize64 == 0 || f.UncompressedSize64 > 12<<10 {
					continue
				}
				r, e := f.Open()
				if e != nil {
					return e
				}
				b, e := io.ReadAll(io.LimitReader(r, 12<<10+1))
				r.Close()
				if e != nil {
					return e
				}
				add(rel+"/"+f.Name, b)
			}
			return nil
		})
		if e != nil {
			t.Fatal(e)
		}
	}
	// Deterministic preregistered key-hash selection, not favorable payloads.
	sort.Slice(out, func(i, j int) bool {
		a, b := sha256.Sum256([]byte(out[i].key)), sha256.Sum256([]byte(out[j].key))
		return bytes.Compare(a[:], b[:]) < 0
	})
	if len(out) < 256 {
		t.Fatal("insufficient authentic small objects", len(out))
	}
	out = out[:min(len(out), 768)]
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	for i := 1; i < len(out); i++ {
		if out[i-1].key == out[i].key {
			t.Fatal("duplicate fixture key")
		}
	}
	h := sha256.New()
	for _, v := range out {
		h.Write([]byte(v.key))
		h.Write(v.bodySHA[:])
	}
	t.Logf("family=%s fixture_items=%d ordered_key_body_digest=%x", family, len(out), h.Sum(nil))
	return out
}

type ot357Row struct {
	key string
	id  [32]byte
}

func ot357Directory(rows []ot357Row) []byte {
	b := binary.AppendUvarint(nil, uint64(len(rows)))
	for _, r := range rows {
		b = binary.AppendUvarint(b, uint64(len(r.key)))
		b = append(b, r.key...)
		b = append(b, r.id[:]...)
	}
	return b
}
func ot357Parse(b []byte) ([]ot357Row, error) {
	n, k := binary.Uvarint(b)
	if k <= 0 || n > uint64(len(b)) {
		return nil, fmt.Errorf("directory count")
	}
	b = b[k:]
	out := make([]ot357Row, 0, n)
	for range n {
		l, k := binary.Uvarint(b)
		if k <= 0 {
			return nil, fmt.Errorf("directory length")
		}
		b = b[k:]
		if l > uint64(len(b)) || uint64(len(b))-l < 32 {
			return nil, fmt.Errorf("directory fields")
		}
		row := ot357Row{string(b[:l]), [32]byte(b[l : l+32])}
		b = b[l+32:]
		if len(out) > 0 && out[len(out)-1].key >= row.key {
			return nil, fmt.Errorf("directory order")
		}
		out = append(out, row)
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("directory trailing")
	}
	return out, nil
}
func ot357Pack(t *testing.T, items []ot357Item, mode string, counts map[[32]byte]int) (int64, int64, time.Duration) {
	t.Helper()
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	data := map[[32]byte][]byte{}
	var batch []compactCandidate
	var rows []ot357Row
	put := func(b []byte) [32]byte {
		k := sha256.Sum256(b)
		if p, ok := data[k]; ok {
			if !bytes.Equal(p, b) {
				t.Fatal("digest inconsistency")
			}
		} else {
			data[k] = b
			batch = append(batch, compactCandidate{sum: k, size: int64(len(b))})
		}
		return k
	}
	for _, v := range items {
		switch mode {
		case "separate":
			put(v.body)
			rows = append(rows, ot357Row{v.key, put(v.man)})
		default:
			inline := mode == "inline" || counts[v.bodySHA] == 1
			row := []byte{0}
			if inline {
				row[0] = 1
			}
			row = binary.AppendUvarint(row, uint64(len(v.man)))
			row = append(row, v.man...)
			if inline {
				row = append(row, v.body...)
			} else {
				put(v.body)
			}
			rows = append(rows, ot357Row{v.key, put(row)})
		}
	}
	dir := ot357Directory(rows)
	dirID := put(dir)
	read := func(k [32]byte) ([]byte, error) {
		p, ok := data[k]
		if !ok {
			return nil, fmt.Errorf("unknown component")
		}
		return p, nil
	}
	p, ents, e := s.stagePack(tierHot, batch, read, func(_ compactCandidate, e error) error { return e }, newBlockCompressor(true, 0))
	if e != nil {
		t.Fatal(e)
	}
	info, e := s.publishPack(tierHot, p, ents)
	if e != nil {
		t.Fatal(e)
	}
	// Exact verified packed bytes, actual directory root, independent row decode.
	for k, want := range data {
		got, e := s.casRead(k)
		if e != nil || !bytes.Equal(got, want) {
			t.Fatal("native component exact", e)
		}
	}
	dirOut, e := s.casRead(dirID)
	if e != nil {
		t.Fatal(e)
	}
	gotRows, e := ot357Parse(dirOut)
	if e != nil || len(gotRows) != len(items) {
		t.Fatal(e)
	}
	// Direct immutable locator reference: all records remain indexed and
	// verified natively, and this captured pack generation is never replaced.
	// Price additional raw fields, not a claimed removal of the native index.
	st := s.packSnap()
	locs := make([]packLoc, len(gotRows))
	for i, row := range gotRows {
		l, ok := st.lookup(row.id)
		if !ok {
			t.Fatal("native direct location")
		}
		locs[i] = l
	}
	get := func(i int, direct bool) []byte {
		v := items[i]
		j := sort.Search(len(gotRows), func(j int) bool { return gotRows[j].key >= v.key })
		if j == len(gotRows) || gotRows[j].key != v.key {
			t.Fatal("key lookup")
		}
		var b []byte
		var e error
		if direct {
			b, e = st.readPacked(gotRows[j].id, locs[j])
		} else {
			b, e = s.casRead(gotRows[j].id)
		}
		if e != nil {
			t.Fatal(e)
		}
		man := b
		var body []byte
		if mode != "separate" {
			if len(b) < 2 || b[0] > 1 {
				t.Fatal("row")
			}
			flag := b[0]
			n, k := binary.Uvarint(b[1:])
			if k <= 0 || n > uint64(len(b)-1-k) {
				t.Fatal("row length")
			}
			man = b[1+k : 1+k+int(n)]
			if flag == 1 {
				body = b[1+k+int(n):]
			} else if len(b) != 1+k+int(n) {
				t.Fatal("external row trailing")
			}
		}
		if sha256.Sum256(man) != v.manSHA || !bytes.Equal(man, v.man) {
			t.Fatal("exact native manifest")
		}
		var m manifestV1
		if e = unmarshalManifest(man, &m); e != nil || len(m.Chunks) != 1 || m.ObjectSHA256 != fmt.Sprintf("%x", v.bodySHA) {
			t.Fatal("native manifest identity", e)
		}
		if body == nil {
			body, e = s.casRead(v.bodySHA)
			if e != nil {
				t.Fatal(e)
			}
		}
		if !bytes.Equal(body, v.body) || sha256.Sum256(body) != v.bodySHA || int64(len(body)) != m.TotalLength {
			t.Fatal("exact object body")
		}
		return body
	}
	for i := range items {
		get(i, false)
		get(i, true)
	}
	var wall time.Duration
	for rot := 0; rot < 2; rot++ {
		for a := 0; a < 2; a++ {
			direct := (rot+a)%2 == 1
			rng := rand.New(rand.NewPCG(357, 1))
			at := time.Now()
			for range 256 {
				get(rng.IntN(len(items)), direct)
			}
			elapsed := time.Since(at)
			if !direct {
				wall = elapsed
			}
			t.Logf("mode=%s rot=%d direct_verified_locator=%v native_staged_pack=%d directory_logical=%d direct_extra_logical=%d record_components=%d random_256_exact_wall=%s", mode, rot, direct, info.size, len(dir), 32+17*len(rows), len(batch), elapsed)
		}
	}
	return info.size, int64(len(dir)), wall
}
func TestBacklogObjectTable357(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_251_ROOT")
	for _, family := range []string{"cldr", "wheel"} {
		t.Run(family, func(t *testing.T) {
			items := ot357Fixture(t, root, family)
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			counts := map[[32]byte]int{}
			var logical int64
			for i := range items {
				v := &items[i]
				counts[v.bodySHA]++
				logical += int64(len(v.body))
				ent, e := seal199Put(s, "b", v.key, v.body, "application/octet-stream", nil)
				if e != nil {
					t.Fatal(e)
				}
				m, b, e := s.readManifestSHA(ent.manifestUUID, ent.manifestSHA256)
				if e != nil || len(m.Chunks) != 1 || m.ObjectSHA256 != fmt.Sprintf("%x", v.bodySHA) {
					t.Fatal("actual single chunk", v.key, e, len(m.Chunks))
				}
				v.man = b
				v.manSHA = ent.manifestSHA256
			}
			if _, e = s.placeAuthorityArchive(t.Context(), 0, true, 0, 0, 0); e != nil {
				t.Fatal(e)
			}
			if e = s.nsPublishNow(0); e != nil {
				t.Fatal(e)
			}
			cp, e := os.Stat(filepath.Join(s.root, "journal", nsGenName))
			if e != nil {
				t.Fatal(e)
			}
			_, _, packed := s.packTotals()
			for _, v := range items {
				ent, m, e := s.headServed("b", v.key)
				if e != nil {
					t.Fatal(e)
				}
				got, e := s.readServedRange(m, 0, ent.size)
				if e != nil || !bytes.Equal(got, v.body) {
					t.Fatal("actual native exact read", e)
				}
			}
			v, e := s.Verify(true)
			if e != nil || !v.OK() {
				t.Fatal("native deep", e, v.Issues)
			}
			t.Logf("family=%s authentic_objects=%d unique_body=%d logical=%d ordinary_native_pack=%d ordinary_derived_checkpoint=%d", family, len(items), len(counts), logical, packed, cp.Size())
			for _, mode := range []string{"separate", "inline", "hybrid"} {
				ot357Pack(t, items, mode, counts)
			}
		})
	}
}
