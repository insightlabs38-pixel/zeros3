package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

type factEntry5437 struct {
	key    qpFactKey
	leaves int
	wire   []byte
}

func catalogue5437(ctx context.Context, s *Store, r *RecordsRoot) (map[qpFactKey]factEntry5437, error) {
	rd, e := s.RecordsOpen(r.ID, r.Gen)
	if e != nil {
		return nil, e
	}
	defer rd.Close()
	if rd.root.Commitment() != r.Commitment() {
		return nil, fmt.Errorf("root identity")
	}
	src, e := s.tqSourceOf(rd, &RecordsQuery{})
	if e != nil {
		return nil, e
	}
	ids, _, e := qpIDs(src)
	if e != nil {
		return nil, e
	}
	fs := src.fields()
	var want []int
	for i, f := range fs {
		if f.Name == "project" || f.Name == "t" || f.Name == "v" {
			want = append(want, i)
		}
	}
	part := src.whole()
	l := &qpLeaves{s: s, tree: rd.root.tree, ids: ids, part: part.lo}
	out := map[qpFactKey]factEntry5437{}
	defer s.beginRead()()
	e = l.walk(part, func(g *qpGroupAt, from, to int) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if !g.facts {
			return nil
		}
		for _, f := range want {
			k := qpFactKey{g.sum, ids[f]}
			z := s.qpGroupOf(k, len(g.node.kids))
			if z == nil {
				return fmt.Errorf("learned fact group missing")
			}
			wire := z.encode()
			d := qpGroupDecode(wire, len(g.node.kids))
			if d == nil || !bytes.Equal(wire, d.encode()) {
				return fmt.Errorf("fact wire")
			}
			out[k] = factEntry5437{k, len(g.node.kids), wire}
		}
		return nil
	})
	return out, e
}
func sameCatalogue5437(a, b map[qpFactKey]factEntry5437) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		x, ok := b[k]
		if !ok || x.leaves != v.leaves || !bytes.Equal(x.wire, v.wire) {
			return false
		}
	}
	return true
}

// Test-only framing: receipt derives exclusively from verified receiver facts.
// A received sidecar is compared to local native analysis and never installed.
func factKeys5437(a map[qpFactKey]factEntry5437) []qpFactKey {
	k := make([]qpFactKey, 0, len(a))
	for x := range a {
		k = append(k, x)
	}
	slices.SortFunc(k, func(a, b qpFactKey) int {
		if c := bytes.Compare(a.node[:], b.node[:]); c != 0 {
			return c
		}
		return bytes.Compare(a.id[:], b.id[:])
	})
	return k
}
func digest5437(v factEntry5437) [32]byte {
	h := sha256.New()
	h.Write(binary.BigEndian.AppendUint32(nil, uint32(v.leaves)))
	h.Write(v.wire)
	var d [32]byte
	copy(d[:], h.Sum(nil))
	return d
}
func receipt5437(a map[qpFactKey]factEntry5437) []byte {
	var b []byte
	for _, k := range factKeys5437(a) {
		b = append(b, k.node[:]...)
		b = append(b, k.id[:]...)
		d := digest5437(a[k])
		b = append(b, d[:]...)
	}
	return b
}
func readReceipt5437(b []byte) (map[qpFactKey][32]byte, error) {
	if len(b)%80 != 0 {
		return nil, fmt.Errorf("receipt length")
	}
	out := map[qpFactKey][32]byte{}
	for len(b) > 0 {
		var k qpFactKey
		var d [32]byte
		copy(k.node[:], b[:32])
		copy(k.id[:], b[32:48])
		copy(d[:], b[48:80])
		if _, ok := out[k]; ok {
			return nil, fmt.Errorf("duplicate receipt key")
		}
		out[k] = d
		b = b[80:]
	}
	return out, nil
}
func delta5437(root [32]byte, a map[qpFactKey]factEntry5437, receipt []byte) ([]byte, int, error) {
	seen, e := readReceipt5437(receipt)
	if e != nil {
		return nil, 0, e
	}
	b := append([]byte("QFD1"), root[:]...)
	b = binary.BigEndian.AppendUint32(b, uint32(len(a)))
	omitted := 0
	for _, k := range factKeys5437(a) {
		v := a[k]
		d := digest5437(v)
		b = append(b, k.node[:]...)
		b = append(b, k.id[:]...)
		b = binary.BigEndian.AppendUint32(b, uint32(v.leaves))
		b = append(b, d[:]...)
		if prior, ok := seen[k]; ok && prior == d {
			b = binary.BigEndian.AppendUint32(b, 0)
			omitted++
			continue
		}
		b = binary.BigEndian.AppendUint32(b, uint32(len(v.wire)))
		b = append(b, v.wire...)
	}
	return b, omitted, nil
}
func applyDelta5437(root [32]byte, b []byte, local map[qpFactKey]factEntry5437) (map[qpFactKey]factEntry5437, error) {
	if len(b) < 40 || string(b[:4]) != "QFD1" || !bytes.Equal(b[4:36], root[:]) {
		return nil, fmt.Errorf("root")
	}
	count := binary.BigEndian.Uint32(b[36:40])
	b = b[40:]
	if int64(count) > int64(len(b))/88 {
		return nil, fmt.Errorf("count")
	}
	out := map[qpFactKey]factEntry5437{}
	for i := uint32(0); i < count; i++ {
		if len(b) < 88 {
			return nil, io.ErrUnexpectedEOF
		}
		var k qpFactKey
		var d [32]byte
		copy(k.node[:], b[:32])
		copy(k.id[:], b[32:48])
		leaves := binary.BigEndian.Uint32(b[48:52])
		copy(d[:], b[52:84])
		n := binary.BigEndian.Uint32(b[84:88])
		b = b[88:]
		if _, ok := out[k]; ok {
			return nil, fmt.Errorf("duplicate key")
		}
		v := factEntry5437{key: k, leaves: int(leaves)}
		if n == 0 {
			p, ok := local[k]
			if !ok || p.leaves != int(leaves) {
				return nil, fmt.Errorf("missing receiver fact")
			}
			v = p
		} else {
			if uint64(n) > uint64(len(b)) {
				return nil, io.ErrUnexpectedEOF
			}
			v.wire = bytes.Clone(b[:n])
			b = b[n:]
		}
		if digest5437(v) != d || qpGroupDecode(v.wire, v.leaves) == nil {
			return nil, fmt.Errorf("fact identity")
		}
		out[k] = v
	}
	if len(b) != 0 {
		return nil, fmt.Errorf("trailing")
	}
	return out, nil
}
func zip5437(b []byte) int {
	var out bytes.Buffer
	w := gzip.NewWriter(&out)
	w.Write(b)
	w.Close()
	return out.Len()
}
func TestActualInventoryFactDelta5437(t *testing.T) {
	f, e := os.Open(os.Getenv("ZS_PYPI5437"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	gz, e := gzip.NewReader(f)
	if e != nil {
		t.Fatal(e)
	}
	defer gz.Close()
	type event struct {
		Project, Filename, Key, SHA256 string
		T, V                           int64
	}
	var rows []event
	sc := bufio.NewScanner(gz)
	sc.Buffer(make([]byte, 65536), 1<<20)
	for sc.Scan() {
		var x event
		if e = json.Unmarshal(sc.Bytes(), &x); e != nil {
			t.Fatal(e)
		}
		rows = append(rows, x)
	}
	if e = sc.Err(); e != nil || len(rows) != 21559 {
		t.Fatal("data", len(rows), e)
	}
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	d, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer d.Close()
	var schema TypedSchema
	if e = json.Unmarshal([]byte(`{"fields":[{"name":"id","type":"int64"},{"name":"project","type":"text"},{"name":"filename","type":"text"},{"name":"keytext","type":"text"},{"name":"sha256","type":"text"},{"name":"t","type":"int64"},{"name":"v","type":"int64"}],"key":["id"]}`), &schema); e != nil {
		t.Fatal(e)
	}
	r, e := s.TypedCreate(&schema, "portable facts")
	if e != nil {
		t.Fatal(e)
	}
	op := func(id, at int, kind string) json.RawMessage {
		x := rows[at]
		b, e := json.Marshal(map[string]any{"op": kind, "row": map[string]any{"id": id, "project": x.Project, "filename": x.Filename, "keytext": x.Key, "sha256": x.SHA256, "t": x.T, "v": x.V}})
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for i := 0; i < 8192; i += 512 {
		q := &TypedBatch{}
		for j := i; j < i+512; j++ {
			q.Raw = append(q.Raw, op(j, j, "insert"))
		}
		if _, e = s.TypedCommit(r.ID, q); e != nil {
			t.Fatal(e)
		}
	}
	head, e := s.RecordsRootAt(r.ID, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.RecordsRetain(r.ID, 1); e != nil {
		t.Fatal("source base retain", e)
	}
	ctx := context.Background()
	global := map[qpFactKey]factEntry5437{}
	naive, archiveBytes, refs := 0, 0, 0
	var prior uint64
	var receiverKnown map[qpFactKey]factEntry5437
	var roots []*RecordsRoot
	for epoch := 0; epoch < 4; epoch++ {
		if epoch > 0 {
			q := &TypedBatch{}
			for i := 0; i < 32; i++ {
				j := i + (epoch-1)*64
				if epoch == 3 {
					j = i * 251 % 8192
				}
				q.Raw = append(q.Raw, op(j, 8192+epoch*64+i, "put"))
			}
			if _, e = s.TypedCommit(r.ID, q); e != nil {
				t.Fatal(e)
			}
			head, e = s.RecordsRootAt(r.ID, 0)
			if e != nil {
				t.Fatal(e)
			}
		}
		if _, e = s.RecordsAnalyze(ctx, RecordsAt{ID: head.ID, Generation: head.Gen, Commitment: fmt.Sprintf("%x", head.Commitment())}, nil); e != nil {
			t.Fatal(e)
		}
		src, e := catalogue5437(ctx, s, head)
		if e != nil || len(src) == 0 {
			t.Fatal("source catalogue", e, len(src))
		}
		var raw bytes.Buffer
		st, e := s.RecordsExport(&raw, r.ID, prior, head.Gen)
		if e != nil {
			t.Fatal("record export", e)
		}
		im, e := d.RecordsImport(bytes.NewReader(raw.Bytes()), false)
		if e != nil || im.Head.Commitment() != head.Commitment() || im.Head.Contents() != head.Contents() {
			t.Fatal("native exact import", e)
		}
		archiveBytes += int(st.Bytes)
		// Source response carries the root commitment plus full current key set.
		// The local map was independently derived after the previous import.
		receipt := receipt5437(receiverKnown)
		fullWire, _, e := delta5437(head.Commitment(), src, nil)
		if e != nil {
			t.Fatal(e)
		}
		delta, omitted, e := delta5437(head.Commitment(), src, receipt)
		if e != nil {
			t.Fatal(e)
		}
		result, e := applyDelta5437(head.Commitment(), delta, receiverKnown)
		if e != nil || !sameCatalogue5437(src, result) {
			t.Fatal("delta exact", epoch, e)
		}
		if _, e = applyDelta5437(head.Commitment(), delta[:len(delta)-1], receiverKnown); e == nil {
			t.Fatal("truncation")
		}
		wrong := head.Commitment()
		wrong[0] ^= 1
		if _, e = applyDelta5437(wrong, delta, receiverKnown); e == nil {
			t.Fatal("wrong root")
		}
		if omitted > 0 {
			if _, e = applyDelta5437(head.Commitment(), delta, nil); e == nil {
				t.Fatal("unavailable known facts")
			}
		}
		t.Logf("transport epoch%d omitted%d receipt%d full%d delta%d net%d gzipFull%d gzipDelta%d gzipReceipt%d archive%d", epoch, omitted, len(receipt), len(fullWire), len(delta), len(receipt)+len(delta), zip5437(fullWire), zip5437(delta), zip5437(receipt), st.Bytes)

		start := time.Now()
		if _, e = d.RecordsAnalyze(ctx, RecordsAt{ID: im.Head.ID, Generation: im.Head.Gen, Commitment: fmt.Sprintf("%x", im.Head.Commitment())}, nil); e != nil {
			t.Fatal("receiver local derivation", e)
		}
		local, e := catalogue5437(ctx, d, im.Head)
		elapsed := time.Since(start)
		if e != nil || !sameCatalogue5437(src, local) {
			t.Fatal("portable exact independently derived facts", epoch, len(src), len(local), e)
		}
		if !sameCatalogue5437(result, local) {
			t.Fatal("independent receiver verify")
		}
		receiverKnown = local
		add, shared, srcBytes := 0, 0, 0
		for k, v := range src {
			n := 88 + len(v.wire)
			srcBytes += n
			naive += n
			refs += 48
			if old, ok := global[k]; ok {
				if old.leaves != v.leaves || !bytes.Equal(old.wire, v.wire) {
					t.Fatal("same fact identity changed")
				}
				shared++
			} else {
				global[k] = v
				add++
			}
		}
		t.Logf("epoch%d generation%d groups%d shared%d new%d sidecarBytes%d archiveBytes%d verifyNs%d", epoch, head.Gen, len(src), shared, add, srcBytes, st.Bytes, elapsed.Nanoseconds())
		prior = head.Gen
		roots = append(roots, head)
	}
	var raw bytes.Buffer
	if _, e = s.RecordsExport(&raw, r.ID, 0, head.Gen); e != nil {
		t.Fatal(e)
	}
	renamed, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer renamed.Close()
	im, e := renamed.RecordsImport(bytes.NewReader(raw.Bytes()), true)
	if e != nil || im.Head.ID == head.ID || im.Head.Contents() != head.Contents() {
		t.Fatal("as-new root", e)
	}
	if _, e = renamed.RecordsAnalyze(ctx, RecordsAt{ID: im.ID, Generation: im.Head.Gen}, nil); e != nil {
		t.Fatal(e)
	}
	other, e := catalogue5437(ctx, renamed, im.Head)
	src, e2 := catalogue5437(ctx, s, head)
	if e != nil || e2 != nil || !sameCatalogue5437(src, other) {
		t.Fatal("as-new fact identities", e, e2)
	}
	keys := make([]qpFactKey, 0, len(global))
	for k := range global {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b qpFactKey) int {
		if c := bytes.Compare(a.node[:], b.node[:]); c != 0 {
			return c
		}
		return bytes.Compare(a.id[:], b.id[:])
	})
	h := sha256.New()
	unique := 0
	for _, k := range keys {
		v := global[k]
		unique += 88 + len(v.wire)
		h.Write(k.node[:])
		h.Write(k.id[:])
		fmt.Fprintf(h, "%d:%d:", v.leaves, len(v.wire))
		h.Write(v.wire)
	}
	for _, r := range roots {
		z, e := d.RecordsRootAt(r.ID, r.Gen)
		if e != nil || z.Commitment() != r.Commitment() {
			t.Fatal("historic receiver", e)
		}
	}
	t.Logf("catalogue entries%d rawNaive%d uniquePayload%d rootReferences%d archiveBytes%d digest%x", len(keys), naive, unique, refs, archiveBytes, h.Sum(nil))
}
