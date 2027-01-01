package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

var pageStop5169 = errors.New("grouped page finished")

func groupKey5169(ix *IndexReader, p string) (string, error) {
	at, _, e := ix.split(p, nil)
	if e != nil {
		return "", e
	}
	return p[:min(len(p), at+1+4)], nil
}
func encodeGroup5169(key string, es []idxEdit, adaptive bool) []byte {
	out := func(mode byte) []byte {
		b := binary.AppendUvarint([]byte{mode}, uint64(len(es)))
		prev := ""
		for _, e := range es {
			suffix := e.key[len(key):]
			if mode == 1 {
				if len(suffix) != 63 || suffix[62] != 0 {
					return nil
				}
				d, err := hex.DecodeString(suffix[:62])
				if err != nil || hex.EncodeToString(d) != suffix[:62] {
					return nil
				}
				suffix = string(d)
			}
			n := 0
			for n < len(prev) && n < len(suffix) && prev[n] == suffix[n] {
				n++
			}
			b = binary.AppendUvarint(b, uint64(n))
			b = binary.AppendUvarint(b, uint64(len(suffix)-n))
			b = append(b, suffix[n:]...)
			b = binary.AppendUvarint(b, uint64(len(e.val)))
			b = append(b, e.val...)
			prev = suffix
		}
		return b
	}
	raw := out(0)
	if adaptive {
		if b := out(1); b != nil && len(b) < len(raw) {
			return b
		}
	}
	return raw
}
func decodeGroup5169(key string, b []byte) ([]idxEdit, error) {
	if len(b) < 2 || b[0] > 1 {
		return nil, fmt.Errorf("group tag")
	}
	mode := b[0]
	b = b[1:]
	u := func() (int, error) {
		n, z := binary.Uvarint(b)
		if z <= 0 || n > uint64(^uint(0)>>1) {
			return 0, fmt.Errorf("group integer")
		}
		b = b[z:]
		return int(n), nil
	}
	n, e := u()
	if e != nil || n == 0 || n > len(b)/3 {
		return nil, fmt.Errorf("group count")
	}
	var out []idxEdit
	prev := ""
	for i := 0; i < n; i++ {
		pre, e := u()
		if e != nil || pre > len(prev) {
			return nil, fmt.Errorf("prefix")
		}
		suf, e := u()
		if e != nil || suf > len(b) {
			return nil, fmt.Errorf("suffix")
		}
		s := prev[:pre] + string(b[:suf])
		b = b[suf:]
		v, e := u()
		if e != nil || v == 0 || v > len(b) || b[0] != 1 {
			return nil, fmt.Errorf("value")
		}
		val := bytes.Clone(b[:v])
		b = b[v:]
		if i > 0 && s <= prev {
			return nil, fmt.Errorf("order")
		}
		prev = s
		if mode == 1 {
			if len(s) != 31 {
				return nil, fmt.Errorf("hex width")
			}
			s = hex.EncodeToString([]byte(s)) + "\x00"
		}
		out = append(out, idxEdit{key: key + s, val: val})
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return out, nil
}

type groupStats5169 struct{ groups, posts, raw int }

func overlay5169(ix *IndexReader, rd *RecordsReader, gl, gh, lo, hi string, down bool) (*idxMerge, *groupStats5169) {
	stats := &groupStats5169{}
	start, end := "\x01"+gl, "\x01"+gh
	if gh == "" {
		end = "\x02"
	}
	var next func() (string, []byte, bool, error)
	if down {
		d := rd.s.idxDownFrom(rd.root.tree, end)
		next = func() (string, []byte, bool, error) {
			k, b, ok := d.next()
			if !ok || k < start {
				return "", nil, false, d.err
			}
			return k, b, true, nil
		}
	} else {
		it := rd.view.iter(start)
		next = func() (string, []byte, bool, error) {
			if !it.next() || it.key >= end {
				return "", nil, false, it.err()
			}
			return it.key, it.val, true, nil
		}
	}
	var es []idxEdit
	src := &idxSource{rank: len(ix.st.Runs) + 1, mem: true, step: func() (string, []byte, bool, error) {
		for {
			for len(es) > 0 {
				p := es[0]
				if down {
					p = es[len(es)-1]
					es = es[:len(es)-1]
				} else {
					es = es[1:]
				}
				if p.key >= lo && (hi == "" || p.key < hi) {
					return p.key, p.val, true, nil
				}
			}
			k, raw, ok, e := next()
			if e != nil || !ok {
				return "", nil, ok, e
			}
			if len(k) < 2 || k[0] != 1 {
				return "", nil, false, fmt.Errorf("group storage namespace")
			}
			b, e := rd.s.idxRowValue(raw)
			if e != nil {
				return "", nil, false, e
			}
			es, e = decodeGroup5169(k[1:], b)
			if e != nil {
				return "", nil, false, e
			}
			stats.groups++
			stats.posts += len(es)
			stats.raw += len(b)
		}
	}}
	m := ix.mergeRuns(nil, len(ix.st.Runs), lo, hi, down)
	if hi == "" || lo < hi {
		m.advance(src)
		m.advance(idxMem(ix.long, lo, hi, down, len(ix.st.Runs)+2))
	}
	return m, stats
}
func TestNativeGroupedBaseOverlay5169(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	s, e := OpenStore(t.TempDir())
	must(e)
	defer s.Close()
	schema := &TypedSchema{Number: 1, Next: 5, Key: []uint32{1}, Fields: []TypedField{{ID: 1, Name: "id", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 2, Name: "project", Type: TypedType{Kind: TypedText}, Since: 1}, {ID: 3, Name: "size", Type: TypedType{Kind: TypedUint64}, Since: 1}, {ID: 4, Name: "filename", Type: TypedType{Kind: TypedText}, Since: 1}}}
	head, e := s.TypedCreate(schema, "real grouped native index")
	must(e)
	type source struct {
		ID       string `json:"id"`
		Project  string `json:"project"`
		V        uint64 `json:"v"`
		Filename string `json:"filename"`
	}
	var src []source
	f, e := os.Open(filepath.Join(os.Getenv("ZS_ROOT5169"), "fixtures/pypi4979/events.jsonl.gz"))
	must(e)
	z, e := gzip.NewReader(f)
	must(e)
	sc := bufio.NewScanner(z)
	sc.Buffer(make([]byte, 64<<10), 4<<20)
	for sc.Scan() {
		var v source
		must(json.Unmarshal(sc.Bytes(), &v))
		v.ID = "1" + v.ID
		src = append(src, v)
	}
	must(sc.Err())
	must(z.Close())
	must(f.Close())
	if len(src) != 21559 {
		t.Fatal(len(src))
	}
	for _, id := range []string{"", "a", "a\x00", "a\x00b", "ABC", "1xx", strings.Repeat("A", 65)} {
		src = append(src, source{ID: id, Project: "numpy", V: 7, Filename: "explicit control"})
	}
	key := func(s string) []TypedValue { return []TypedValue{TypedBytes(s)} }
	b := TypedBatch{Expect: head.Gen}
	for _, v := range src {
		b.Ops = append(b.Ops, TypedOp{Op: "put", Key: key(v.ID), Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(v.Project)}, {ID: 3, TypedValue: TypedUint(v.V)}, {ID: 4, TypedValue: TypedBytes(v.Filename)}}})
	}
	res, e := s.TypedCommit(head.ID, &b)
	must(e)
	head = res.Root
	// Actual native index, descending string tuple, included numeric and text bytes.
	idef := IndexDef{Source: head.ID, Format: "typed", Fields: []IndexField{{ID: 2, Desc: true}}, Include: []IndexField{{ID: 3}, {ID: 4}}}
	ixr, e := s.IndexCreate(idef, IndexRefreshOptions{Gen: head.Gen})
	must(e)
	g, e := s.RecordsCreate("test-only grouped base posting map")
	must(e)
	prev := map[string][]byte{}
	var oldToken string
	for phase := 0; phase < 4; phase++ {
		if phase > 0 {
			b := TypedBatch{Expect: head.Gen}
			n := 20
			if phase == 2 {
				n = 1024
			} else if phase == 3 {
				n = 4096
			}
			for i := 0; i < n; i++ {
				j := (i*773 + phase*17) % 21559
				v := &src[j]
				v.Project = src[(j+257)%21559].Project
				v.V += uint64(phase + 1)
				v.Filename += ".updated"
				b.Ops = append(b.Ops, TypedOp{Op: "update", Key: key(v.ID), Set: []TypedCell{{ID: 2, TypedValue: TypedBytes(v.Project)}, {ID: 3, TypedValue: TypedUint(v.V)}, {ID: 4, TypedValue: TypedBytes(v.Filename)}}})
			}
			q, e := s.TypedCommit(head.ID, &b)
			must(e)
			head = q.Root
			// Forced current index must not serve a different contents cut.
			if _, e = s.IndexSelect(context.Background(), ixr.ID, head.Gen, IndexQuery{Eq: []IndexValue{IndexText("numpy")}, Plan: "index", Limit: 1}, func(IndexEntry) error { return nil }); !errors.Is(e, errIndexStale) {
				t.Fatal("stale index served", e)
			}
			ixr, e = s.IndexRefresh(ixr.ID, IndexRefreshOptions{Gen: head.Gen})
			must(e)
		}
		ix, e := s.IndexFor(ixr.ID, head)
		must(e)
		if ix.Answers(head) == "" || !ix.st.Complete {
			t.Fatal("not ready")
		}
		_, e = s.IndexVerify(context.Background(), ixr.ID, ix.rd.root.Gen)
		must(e)
		m := ix.merge(nil, "", "", false)
		var full []idxEdit
		for p, ok := m.live(); ok; p, ok = m.live() {
			p.val = bytes.Clone(p.val)
			full = append(full, p)
		}
		must(m.err)
		if len(full) != len(src) {
			t.Fatal("live posting count", len(full))
		}
		groups := map[string][]idxEdit{}
		var base []idxEdit
		reg := ix.region(idxBase, "", "", false, 0)
		for {
			k, raw, ok, e := reg.step()
			must(e)
			if !ok {
				break
			}
			v, e := s.idxRowValue(raw)
			must(e)
			p := idxEdit{key: k, val: bytes.Clone(v)}
			if p.gone() {
				t.Fatal("base tombstone")
			}
			gk, e := groupKey5169(ix, k)
			must(e)
			groups[gk] = append(groups[gk], p)
			base = append(base, p)
		}
		now := map[string][]byte{}
		var generic, adapt int64
		binaryGroups := 0
		var ops []RecordOp
		for k, es := range groups {
			old := encodeGroup5169(k, es, false)
			v := encodeGroup5169(k, es, true)
			generic += int64(len(old))
			adapt += int64(len(v))
			if v[0] == 1 {
				binaryGroups++
			}
			now[k] = v
			if !bytes.Equal(v, prev[k]) {
				ops = append(ops, RecordOp{Op: "put", Key: "\x01" + k, Value: v})
			}
		}
		if binaryGroups == 0 {
			t.Fatal("binary specialization vacuous")
		}
		for k := range prev {
			if now[k] == nil {
				ops = append(ops, RecordOp{Op: "delete", Key: "\x01" + k})
			}
		}
		var groupNode int64
		if len(ops) > 0 {
			r, e := s.RecordsCommit(g.ID, &RecordBatch{Expect: g.Gen, Ops: ops})
			must(e)
			g = r.Root
			groupNode = r.NodeBytes
		}
		t.Logf("phase=%d runs=%d native_run_rows=%d base_posts=%d live=%d native_index_rows=%d native_index_value_bytes=%d grouped_rows=%d generic_bytes=%d adaptive_bytes=%d binary_groups=%d changed_base_groups=%d group_node_bytes=%d native_refresh_node_bytes=%d native_folded=%d", phase, len(ix.st.Runs), ix.st.runRows(), len(base), len(full), ix.rd.root.Records, ix.rd.root.ValueBytes, g.Records, generic, adapt, binaryGroups, len(ops), groupNode, ixr.NodeBytes, ixr.Folded)
		prev = now
		rd, e := s.RecordsOpen(g.ID, g.Gen)
		must(e)
		pos := 0
		_, e = rd.Scan(RecordsScan{From: "\x01", To: "\x02", Values: true, Limit: recScanMax}, func(r Record) error {
			es, e := decodeGroup5169(r.Key[1:], r.Value)
			if e != nil {
				return e
			}
			for _, p := range es {
				if pos >= len(base) || p.key != base[pos].key || !bytes.Equal(p.val, base[pos].val) {
					return fmt.Errorf("base posting differs")
				}
				pos++
			}
			return nil
		})
		must(e)
		if pos != len(base) {
			t.Fatal("base rows", pos, len(base))
		}
		merged, st := overlay5169(ix, rd, "", "", "", "", false)
		pos = 0
		for p, ok := merged.live(); ok; p, ok = merged.live() {
			if pos >= len(full) || p.key != full[pos].key || !bytes.Equal(p.val, full[pos].val) {
				t.Fatal("merged live posting differs", pos)
			}
			pos++
		}
		must(merged.err)
		if pos != len(full) {
			t.Fatal("live rows", pos, len(full))
		}
		t.Logf("phase=%d full_overlay_rows=%d group_reads=%d decoded=%d group_value_bytes=%d exact=true", phase, pos, st.groups, st.posts, st.raw)
		prefix := "n"
		qs := []IndexQuery{{Limit: 17, Plan: "index"}, {Eq: []IndexValue{IndexText("numpy")}, Limit: 64, Plan: "index"}, {Prefix: &prefix, Limit: 31, Plan: "index", Reverse: true}, {From: &IndexBound{Value: IndexText("m")}, To: &IndexBound{Value: IndexText("z"), Exclusive: true}, Limit: 127, Plan: "index"}, {Eq: []IndexValue{IndexText("not-present")}, Limit: 7, Plan: "index"}}
		for qi, q := range qs {
			if phase > 0 && qi == 0 {
				bad := q
				bad.After = oldToken
				lo, hi, e := ix.bounds(&bad)
				must(e)
				if _, e = ix.after(&bad, ix.st.Contents, lo, hi); e == nil {
					t.Fatal("stale token accepted")
				}
			}
			for page := 0; page < 4; page++ {
				var want []string
				native, e := s.IndexSelect(context.Background(), ixr.ID, head.Gen, q, func(r IndexEntry) error { b, e := json.Marshal(r); want = append(want, string(b)); return e })
				must(e)
				lo, hi, e := ix.bounds(&q)
				must(e)
				after, e := ix.after(&q, ix.st.Contents, lo, hi)
				must(e)
				gl, gh := lo, hi
				if after != "" {
					k, e := groupKey5169(ix, after)
					must(e)
					if q.Reverse {
						hi = after
						gh, _ = recPrefixEnd(k)
					} else {
						lo = after + "\x00"
						gl = k
					}
				}
				var got []string
				last := ""
				more := false
				merged, stats := overlay5169(ix, rd, gl, gh, lo, hi, q.Reverse)
				for p, ok := merged.live(); ok; p, ok = merged.live() {
					if len(got) == q.Limit {
						more = true
						break
					}
					v, e := ix.entry(p)
					must(e)
					b, e := json.Marshal(v)
					must(e)
					got = append(got, string(b))
					last = p.key
				}
				must(merged.err)
				groupsRead, postsDecoded, rawBytes := stats.groups, stats.posts, stats.raw
				next := ""
				if more {
					next = base64.RawURLEncoding.EncodeToString(append(ix.tokenHead(&q, ix.st.Contents), last...))
				}
				if len(got) != len(want) || next != native.Next {
					t.Fatal("page length/token", phase, qi, page, len(got), len(want), next, native.Next)
				}
				for i := range got {
					if got[i] != want[i] {
						t.Fatal("included/page ordering", phase, qi, page, i)
					}
				}
				t.Logf("phase=%d query=%d page=%d rows=%d groups=%d decoded_postings=%d group_value_bytes=%d exact_token=%t", phase, qi, page, len(got), groupsRead, postsDecoded, rawBytes, next == native.Next)
				if qi == 0 && page == 0 {
					oldToken = next
				}
				q.After = next
				if next == "" {
					break
				}
			}
		}
		must(rd.Close())
		must(ix.Close())
	}
	v, e := s.Verify(true)
	must(e)
	if !v.OK() {
		t.Fatal(v)
	}
}
