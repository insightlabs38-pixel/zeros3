package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

type shard5167 struct {
	Name                                string
	Start, End, Rows                    int
	Bytes, Prefix                       int
	Whole, PrefixSHA, FooterSHA, Fields string
	HashState                           []byte
}
type manifest5167 struct {
	Version                           int
	Source, Commitment, Schema, Codec string
	Gen                               uint64
	Width                             int
	Shards                            []shard5167
}
type proof5167 struct {
	File       string `json:"file"`
	Phase      int    `json:"phase"`
	Codec      string `json:"codec"`
	Start      int    `json:"start"`
	End        int    `json:"end"`
	Count      int    `json:"count"`
	Generation uint64 `json:"generation"`
	Commitment string `json:"commitment"`
	Schema     string `json:"schema"`
	SHA        string `json:"sha"`
	PrefixSHA  string `json:"prefix_sha"`
	Prefix     int    `json:"prefix"`
}

func sum5167(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func footerBounds5167(r io.ReaderAt, n int64) (int64, []byte, error) {
	if n < 12 {
		return 0, nil, errors.New("short")
	}
	var h [4]byte
	var tail [8]byte
	if _, e := r.ReadAt(h[:], 0); e != nil || string(h[:]) != "PAR1" {
		return 0, nil, errors.New("magic")
	}
	if _, e := r.ReadAt(tail[:], n-8); e != nil || string(tail[4:]) != "PAR1" {
		return 0, nil, errors.New("trailer")
	}
	l := int64(binary.LittleEndian.Uint32(tail[:4]))
	if l < 1 || l > pqFooterMax || l > n-12 {
		return 0, nil, errors.New("footer bounds")
	}
	at := n - 8 - l
	b := make([]byte, l)
	got, e := r.ReadAt(b, at)
	if e != nil || got != len(b) {
		return 0, nil, errors.New("footer short")
	}
	return at, b, nil
}
func parse5167(b []byte) (*tcFields, map[string]*tcFields, error) {
	bad := func(s string) (*tcFields, map[string]*tcFields, error) { return nil, nil, errors.New(s) }
	if len(b) == 0 || len(b) > pqFooterMax {
		return bad("footer size")
	}
	r := &tcReader{b: b, most: 1 << 22}
	m := r.fields(0)
	if r.err != nil || len(r.b) != 0 || !bytes.Equal(tcAppendFields(nil, m), b) {
		return bad("not exact canonical native footer")
	}
	seen := map[int16]bool{}
	for _, f := range *m {
		if seen[f.id] {
			return bad("duplicate top level")
		}
		seen[f.id] = true
	}
	if m.index(8) >= 0 {
		return bad("encrypted metadata")
	}
	c, ok := tcGet[[]byte](m, 6)
	if !ok || string(c) != "ZeroS3 typed-parquet version 1" {
		return bad("foreign producer")
	}
	l, ok := tcGet[*tcList](m, 5)
	if !ok {
		return bad("missing key values")
	}
	kv, ok := tcStructs(l)
	if !ok {
		return bad("not key values")
	}
	out := map[string]*tcFields{}
	for _, f := range kv {
		k, ok := tcGet[[]byte](f, 1)
		v, ok2 := tcGet[[]byte](f, 2)
		if !ok || !ok2 || v == nil || out[string(k)] != nil || len(*f) != 2 {
			return bad("malformed metadata")
		}
		out[string(k)] = f
	}
	return m, out, nil
}
func rebind5167(footer []byte, prior manifest5167, sh shard5167, head *RecordsRoot) ([]byte, error) {
	m, kv, e := parse5167(footer)
	if e != nil {
		return nil, e
	}
	if head.ID != prior.Source || hex.EncodeToString(head.SchemaHash[:]) != prior.Schema || head.Gen <= prior.Gen {
		return nil, errors.New("source not same schema/line")
	}
	for k, v := range map[string]string{"zeros3.commitment": prior.Commitment, "zeros3.generation": strconv.FormatUint(prior.Gen, 10), "zeros3.schema_hash": prior.Schema, "zeros3.fields": sh.Fields, "zeros3.state_encoding": "0 missing;1 null;2 present"} {
		f := kv[k]
		if f == nil {
			return nil, errors.New("missing key")
		}
		b, ok := tcGet[[]byte](f, 2)
		if !ok || string(b) != v {
			return nil, fmt.Errorf("old receipt differs %s", k)
		}
	}
	if sum5167(footer) != sh.FooterSHA {
		return nil, errors.New("old footer digest")
	}
	kv["zeros3.commitment"].set(2, tcBinary, []byte(hex.EncodeToString(head.commit[:])))
	kv["zeros3.generation"].set(2, tcBinary, []byte(strconv.FormatUint(head.Gen, 10)))
	return tcAppendFields(nil, m), nil
}
func receipt5167(name string, lo, hi, count int, p []byte) (shard5167, error) {
	off, footer, e := footerBounds5167(bytes.NewReader(p), int64(len(p)))
	if e != nil {
		return shard5167{}, e
	}
	_, kv, e := parse5167(footer)
	if e != nil {
		return shard5167{}, e
	}
	f := kv["zeros3.fields"]
	if f == nil {
		return shard5167{}, errors.New("no fields")
	}
	fields, ok := tcGet[[]byte](f, 2)
	if !ok {
		return shard5167{}, errors.New("field mapping")
	}
	h := sha256.New()
	h.Write(p[:off])
	state, e := h.(encoding.BinaryMarshaler).MarshalBinary()
	if e != nil {
		return shard5167{}, e
	}
	return shard5167{name, lo, hi, count, len(p), int(off), sum5167(p), hex.EncodeToString(h.Sum(nil)), sum5167(footer), string(fields), state}, nil
}
func suffix5167(sh shard5167, footer []byte) ([]byte, string, error) {
	h := sha256.New()
	if e := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(sh.HashState); e != nil {
		return nil, "", e
	}
	if hex.EncodeToString(h.Sum(nil)) != sh.PrefixSHA {
		return nil, "", errors.New("prefix state digest")
	}
	b := append(bytes.Clone(footer), binary.LittleEndian.AppendUint32(nil, uint32(len(footer)))...)
	b = append(b, "PAR1"...)
	h.Write(b)
	return b, hex.EncodeToString(h.Sum(nil)), nil
}
func TestNativeIncrementalDerivedParquet5167(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	root := os.Getenv("ZS_ROOT5167")
	out := os.Getenv("ZS_OUT5167")
	must(os.MkdirAll(out, 0700))
	f, e := os.Open(filepath.Join(root, "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	var raw [][]byte
	var sizes []uint64
	var names []string
	for sc.Scan() {
		var r struct {
			V        uint64
			Filename string
		}
		must(json.Unmarshal(sc.Bytes(), &r))
		raw = append(raw, bytes.Clone(sc.Bytes()))
		sizes = append(sizes, r.V)
		names = append(names, r.Filename)
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(raw) != 21559 {
		t.Fatal(len(raw))
	}
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	defer func() { s.Close() }()
	schema := &TypedSchema{Number: 1, Next: 5, Key: []uint32{1}, Fields: []TypedField{
		{ID: 1, Name: "id", Type: TypedType{Kind: TypedUint64}, Since: 1},
		{ID: 2, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1, Optional: true, Nullable: true},
		{ID: 3, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1},
		{ID: 4, Name: "source", Type: TypedType{Kind: TypedBinary}, Since: 1},
	}}
	head, e := s.TypedCreate(schema, "incremental Parquet real source")
	must(e)
	key := func(i int) []TypedValue { return []TypedValue{TypedUint(uint64(i))} }
	cell := func(id uint32, v TypedValue) TypedCell { return TypedCell{ID: id, TypedValue: v} }
	initial := TypedBatch{Expect: head.Gen}
	for i, v := range sizes {
		val := TypedUint(v)
		if i%31 == 0 {
			val = TypedValue{State: TypedNull}
		} else if i%37 == 0 {
			val = TypedValue{State: TypedMissing}
		}
		cells := []TypedCell{cell(3, TypedBytes(names[i])), cell(4, TypedBytes(raw[i]))}
		if val.State != TypedMissing {
			cells = append(cells, cell(2, val))
		}
		initial.Ops = append(initial.Ops, TypedOp{Op: "put", Key: key(i), Set: cells})
	}
	q, e := s.TypedCommit(head.ID, &initial)
	must(e)
	head = q.Root
	const width = 4096
	const nParts = 6
	const universe = nParts * width
	type arm struct {
		codec      string
		stock, alt *FileTreeRoot
		previous   [2]map[[32]byte]int64
	}
	aa := []arm{{codec: "none"}, {codec: "zstd"}}
	for i := range aa {
		a := &aa[i]
		a.stock, e = s.FileTreeCreate()
		must(e)
		a.alt, e = s.FileTreeCreate()
		must(e)
		a.previous = [2]map[[32]byte]int64{{}, {}}
	}
	var caps []*CaptureResult
	series := newUUIDv7()
	var old *RecordsRoot
	var allProof []proof5167
	fields := []string{"id", "size", "source"}
	kinds := []TypedType{{Kind: TypedUint64}, {Kind: TypedUint64}, {Kind: TypedBinary}}
	readAll := func(r *FileTreeReader, name string) []byte {
		f, e := r.Open(name)
		must(e)
		b := make([]byte, f.Info.Size)
		n, e := f.ReadAt(b, 0)
		if e != nil && e != io.EOF {
			must(e)
		}
		if n != len(b) {
			t.Fatal("short", name)
		}
		return b
	}
	member := func(c *CaptureResult, n string) CaptureMember {
		for _, m := range c.Members {
			if m.Name == n {
				return m
			}
		}
		t.Fatal("missing capture member", n)
		return CaptureMember{}
	}
	for phase := 0; phase < 5; phase++ {
		if phase > 0 {
			old = head
			b := TypedBatch{Expect: head.Gen}
			switch phase {
			case 1:
				for i := 17; i < 37; i++ {
					b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{cell(3, TypedBytes(names[i]+".changed"))}})
				}
			case 2:
				for i := 17; i < 37; i++ {
					b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(i), Set: []TypedCell{cell(2, TypedUint(sizes[i]+uint64(1000+i-17)))}})
				}
			case 3:
				b.Ops = []TypedOp{{Op: "delete", Key: key(18)}, {Op: "put", Key: key(len(raw) + 7), Set: []TypedCell{cell(2, TypedUint(sizes[1])), cell(3, TypedBytes(names[1])), cell(4, TypedBytes(raw[1]))}}}
			case 4:
				b.Evolve = []TypedChange{{Op: "add", Field: &typedFieldJSON{Name: "extra", Type: TypedType{Kind: TypedUint64}, Optional: true}}}
			}
			q, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = q.Root
		}
		changed := map[int]bool{}
		callbacks := 0
		if old == nil || old.SchemaHash != head.SchemaHash {
			for i := 0; i < nParts; i++ {
				changed[i] = true
			}
		} else {
			prior, e := s.CaptureAt(series, caps[len(caps)-1].Generation, true)
			must(e)
			m := member(prior, "source")
			if m.ID != old.ID || m.Generation != old.Gen || m.Commitment != hex.EncodeToString(old.commit[:]) {
				t.Fatal("old source capture")
			}
			a, b, e := s.TypedDiff(old.ID, old.Gen, head.ID, head.Gen, fields, true, func(c *TypedRowChange) error {
				callbacks++
				r := c.To
				if r == nil {
					r = c.From
				}
				if r == nil || len(r.Values) != 3 {
					return errors.New("diff row")
				}
				i := int(r.Values[0].Uint())
				if i < 0 || i >= universe {
					return errors.New("key outside declared partition")
				}
				same := c.From != nil && c.To != nil
				if same {
					for i, typ := range kinds {
						if !typ.equal(&c.From.Values[i], &c.To.Values[i]) {
							same = false
							break
						}
					}
				}
				if !same {
					changed[i/width] = true
				}
				return nil
			})
			must(e)
			if a.commit != old.commit || b.commit != head.commit {
				t.Fatal("diff source roots")
			}
		}
		wantChanged := []int{6, 0, 1, 2, 6}[phase]
		if len(changed) != wantChanged {
			t.Fatal("partition invalidation", phase, changed)
		}
		rd, e := s.TypedOpen(head.ID, head.Gen)
		must(e)
		var members []CaptureMember
		members = append(members, CaptureMember{Name: "source", Kind: "records", ID: head.ID})
		for i := range aa {
			a := &aa[i]
			sw, e := s.FileTreeOpen(a.stock.Tree, a.stock.Gen)
			must(e)
			aw, e := s.FileTreeOpen(a.alt.Tree, a.alt.Gen)
			must(e)
			now := manifest5167{Version: 1, Source: head.ID, Commitment: hex.EncodeToString(head.commit[:]), Schema: hex.EncodeToString(head.SchemaHash[:]), Codec: a.codec, Gen: head.Gen, Width: width}
			var prev manifest5167
			var pr *FileTreeReader
			if phase > 0 {
				c, e := s.CaptureAt(series, caps[len(caps)-1].Generation, true)
				must(e)
				m := member(c, "alt-"+a.codec)
				if m.ID != a.alt.Tree || m.Generation != a.alt.Gen || m.Commitment != hex.EncodeToString(a.alt.commit[:]) {
					t.Fatal("old output capture")
				}
				pr, e = s.FileTreeOpenReader(m.ID, m.Generation)
				must(e)
				must(exactJSON(readAll(pr, "manifest.json"), &prev))
				if prev.Version != 1 || prev.Source != old.ID || prev.Gen != old.Gen || prev.Commitment != hex.EncodeToString(old.commit[:]) || prev.Schema != hex.EncodeToString(old.SchemaHash[:]) || prev.Codec != a.codec || prev.Width != width || len(prev.Shards) != nParts {
					t.Fatal("prior manifest scope")
				}
			}
			var altRead, stockRead, altRows, stockRows, oldPrefix, literal, whole int64
			for part := 0; part < nParts; part++ {
				lo, hi := part*width, (part+1)*width
				name := fmt.Sprintf("part-%05d.parquet", part)
				var altReceipt shard5167
				if changed[part] {
					var buf bytes.Buffer
					st, e := rd.WriteParquet(&buf, TypedScan{Fields: fields, From: key(lo), To: key(hi), Limit: recScanMax, MaxBytes: 1 << 30}, 512, 16<<20, a.codec)
					must(e)
					if st.Next != "" {
						t.Fatal("partial derived scan")
					}
					altRead += st.RowBytes + st.LargeBytes
					altRows += int64(st.Rows)
					literal += int64(buf.Len())
					altReceipt, e = receipt5167(name, lo, hi, st.Rows, buf.Bytes())
					must(e)
					must(aw.Apply(&FileTreeOp{Op: "put", Path: name, Data: buf.Bytes()}))
				} else {
					sh := prev.Shards[part]
					if sh.Name != name || sh.Start != lo || sh.End != hi || sh.Rows < 0 || sh.Prefix < 4 || sh.Bytes <= sh.Prefix {
						t.Fatal("prior receipt bounds")
					}
					f, e := pr.Open(name)
					must(e)
					off, footer, e := footerBounds5167(f, f.Info.Size)
					must(e)
					if off != int64(sh.Prefix) || f.Info.Size != int64(sh.Bytes) {
						t.Fatal("prior immutable file geometry")
					}
					rebound, e := rebind5167(footer, prev, sh, head)
					must(e)
					data, sha, e := suffix5167(sh, rebound)
					must(e)
					bad := sh
					bad.HashState = bytes.Clone(sh.HashState)
					bad.HashState[0] ^= 1
					if _, _, e = suffix5167(bad, rebound); e == nil {
						t.Fatal("bad state accepted")
					}
					wrong := prev
					wrong.Commitment = repWrong5167(prev.Commitment)
					if _, e = rebind5167(footer, wrong, sh, head); e == nil {
						t.Fatal("wrong old receipt accepted")
					}
					n := off
					src := ComposeSource{Tree: a.alt.Tree, Generation: a.alt.Gen, Commitment: hex.EncodeToString(a.alt.commit[:]), Path: name}
					must(aw.Apply(&FileTreeOp{Op: "compose", Path: name, All: true, SHA256: sha, Ranges: []RootRange{{From: &src, Length: &n}, {Data: data}}}))
					altReceipt = sh
					altReceipt.Bytes = sh.Prefix + len(data)
					altReceipt.Whole = sha
					altReceipt.FooterSHA = sum5167(rebound)
					oldPrefix += off
					literal += int64(len(data))
				}
				// Separate oracle, not used to choose or produce reusable data.
				var full bytes.Buffer
				st, e := rd.WriteParquet(&full, TypedScan{Fields: fields, From: key(lo), To: key(hi), Limit: recScanMax, MaxBytes: 1 << 30}, 512, 16<<20, a.codec)
				must(e)
				if st.Next != "" {
					t.Fatal("partial oracle")
				}
				stockRows += int64(st.Rows)
				stockRead += st.RowBytes + st.LargeBytes
				whole += int64(full.Len())
				oracle, e := receipt5167(name, lo, hi, st.Rows, full.Bytes())
				must(e)
				if altReceipt.Name != oracle.Name || altReceipt.Rows != oracle.Rows || altReceipt.Whole != oracle.Whole || altReceipt.PrefixSHA != oracle.PrefixSHA || altReceipt.Prefix != oracle.Prefix || altReceipt.FooterSHA != oracle.FooterSHA || altReceipt.Fields != oracle.Fields || !bytes.Equal(altReceipt.HashState, oracle.HashState) {
					t.Fatal("receipt differs from independent full writer", phase, a.codec, part, altReceipt.Whole, oracle.Whole)
				}
				now.Shards = append(now.Shards, altReceipt)
				must(sw.Apply(&FileTreeOp{Op: "put", Path: name, Data: full.Bytes()}))
			}
			manifest, e := json.Marshal(now)
			must(e)
			must(aw.Apply(&FileTreeOp{Op: "put", Path: "manifest.json", Data: manifest}))
			var named, copied int64
			if aw.from != nil {
				named, copied = aw.from.named, aw.from.copied
			}
			a.stock, e = sw.Commit()
			must(e)
			a.alt, e = aw.Commit()
			must(e)
			must(sw.Close())
			must(aw.Close())
			if pr != nil {
				must(pr.Close())
			}
			if phase == 1 && (altRows != 0 || altRead != 0) {
				t.Fatal("unselected changed source read")
			}
			for j, fr := range []*FileTreeRoot{a.stock, a.alt} {
				r, e := s.FileTreeOpenReader(fr.Tree, fr.Gen)
				must(e)
				ext := map[[32]byte]int64{}
				for _, sh := range now.Shards {
					b := readAll(r, sh.Name)
					if len(b) != sh.Bytes || sum5167(b) != sh.Whole {
						t.Fatal("file proof", phase, j, sh.Name)
					}
					if j == 1 {
						fn := fmt.Sprintf("%s-p%d-%s", a.codec, phase, sh.Name)
						must(os.WriteFile(filepath.Join(out, fn), b, 0600))
						allProof = append(allProof, proof5167{fn, phase, a.codec, sh.Start, sh.End, sh.Rows, head.Gen, now.Commitment, now.Schema, sh.Whole, sh.PrefixSHA, sh.Prefix})
					}
					f, e := r.Open(sh.Name)
					must(e)
					es, e := r.st.view.extents(f.Info.Ino, 0, f.Info.Size)
					must(e)
					for _, x := range es {
						x.chunks(func(d [32]byte, n int64) {
							if v, ok := ext[d]; ok && v != n {
								t.Fatal("extent length")
							}
							ext[d] = n
						})
					}
				}
				if j == 1 && !bytes.Equal(readAll(r, "manifest.json"), manifest) {
					t.Fatal("manifest")
				}
				var added int64
				for d, n := range ext {
					if _, ok := a.previous[j][d]; !ok {
						added += n
					}
				}
				a.previous[j] = ext
				must(r.Close())
				t.Logf("phase=%d codec=%s arm=%d parquet_new_referenced_raw=%d unique_extents=%d", phase, a.codec, j, added, len(ext))
			}
			t.Logf("phase=%d codec=%s changed=%d diff_callbacks=%d stock_rows=%d alt_rows=%d stock_scan=%d alt_scan=%d whole=%d literal=%d prefix=%d named=%d copied=%d manifest=%d", phase, a.codec, len(changed), callbacks, stockRows, altRows, stockRead, altRead, whole, literal, oldPrefix, named, copied, len(manifest))
			members = append(members, CaptureMember{Name: "stock-" + a.codec, Kind: "tree", ID: a.stock.Tree}, CaptureMember{Name: "alt-" + a.codec, Kind: "tree", ID: a.alt.Tree})
		}
		must(rd.Close())
		cap, e := s.CaptureTake(CaptureRequest{Version: captureVersion, Series: series, New: phase == 0, Name: "typed-incremental-Parquet-proof", Operation: newUUIDv7(), Members: members}, nil)
		must(e)
		if len(cap.Missing) != 0 || len(cap.Members) != 5 || member(cap, "source").Commitment != hex.EncodeToString(head.commit[:]) {
			t.Fatal("capture source")
		}
		for _, a := range aa {
			if member(cap, "alt-"+a.codec).Commitment != hex.EncodeToString(a.alt.commit[:]) || member(cap, "stock-"+a.codec).Commitment != hex.EncodeToString(a.stock.commit[:]) {
				t.Fatal("capture output")
			}
		}
		caps = append(caps, cap)
	}
	_, e = s.RecordsRetain(head.ID, 1)
	must(e)
	for _, a := range aa {
		_, e = s.FileTreeRetain(a.alt.Tree, 1)
		must(e)
		_, e = s.FileTreeRetain(a.stock.Tree, 1)
		must(e)
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	for _, c := range caps {
		v, e := s.CaptureAt(series, c.Generation, true)
		must(e)
		if v.Commitment != c.Commitment || len(v.Missing) != 0 {
			t.Fatal("historical capture")
		}
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
	b, e := json.Marshal(allProof)
	must(e)
	must(os.WriteFile(filepath.Join(out, "receipt.json"), b, 0600))
	t.Logf("files=%d actual native capture generations=%d", len(allProof), len(caps))
}
func repWrong5167(s string) string {
	if s[0] == '0' {
		return "1" + s[1:]
	}
	return "0" + s[1:]
}
