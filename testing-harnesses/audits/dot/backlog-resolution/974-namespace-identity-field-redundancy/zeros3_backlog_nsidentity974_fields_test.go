package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"testing"
)

type identity974 struct{ uuid, etag [16]byte }

func collectIdentity974(t *testing.T, table *nsTable) ([]identity974, int, int) {
	var out []identity974
	payloadBytes, other := 0, 0
	add := func(u, e string) {
		uuid, ok := nsParseUUID(u)
		var etag [16]byte
		if !ok || len(e) != 32 {
			other++
			return
		}
		n, err := hex.Decode(etag[:], []byte(e))
		if !ok || len(e) != 32 || n != 16 || err != nil || string(nsAppendUUID(nil, uuid[:])) != u || hex.EncodeToString(etag[:]) != e {
			other++
			return
		}
		out = append(out, identity974{uuid, etag})
	}
	it := table.iter("")
	for ; it.ok; it.next() {
		payloadBytes += len(it.payload)
		if table.hist {
			vs, e := table.g.decodeHistory(it.payload)
			if e != nil {
				t.Fatal(e)
			}
			for _, v := range vs {
				add(v.manifestUUID, v.etag)
			}
		} else {
			v, e := table.g.decodeObject(it.payload)
			if e != nil {
				t.Fatal(e)
			}
			add(v.manifestUUID, v.etag)
		}
	}
	if it.err != nil {
		t.Fatal(it.err)
	}
	return out, payloadBytes, other
}
func modelUUID974(t *testing.T, rows []identity974) int {
	// Prefix delta stream, with independent exact 10-byte suffix, decode
	// and compare every bit. This is a test-owned encoding, no native format.
	var b []byte
	var prior int64
	for i, r := range rows {
		var buf [8]byte
		copy(buf[2:], r.uuid[:6])
		v := int64(binary.BigEndian.Uint64(buf[:]))
		if i == 0 {
			b = append(b, r.uuid[:6]...)
		} else {
			b = binary.AppendVarint(b, v-prior)
		}
		b = append(b, r.uuid[6:]...)
		prior = v
	}
	p := b
	prior = 0
	for i, r := range rows {
		var x [16]byte
		if i == 0 {
			copy(x[:6], p[:6])
			p = p[6:]
			var v [8]byte
			copy(v[2:], x[:6])
			prior = int64(binary.BigEndian.Uint64(v[:]))
		} else {
			delta, n := binary.Varint(p)
			if n <= 0 {
				t.Fatal("reference delta")
			}
			p = p[n:]
			prior += delta
			var v [8]byte
			binary.BigEndian.PutUint64(v[:], uint64(prior))
			copy(x[:6], v[2:])
		}
		copy(x[6:], p[:10])
		p = p[10:]
		if x != r.uuid {
			t.Fatal("exact UUID replay")
		}
	}
	if len(p) != 0 {
		t.Fatal("uuid trailing")
	}
	return len(b) + 1
}
func modelETag974(t *testing.T, rows []identity974) (int, int) {
	d := map[[16]byte]uint64{}
	var a [][16]byte
	var ids []byte
	for _, r := range rows {
		idx, ok := d[r.etag]
		if !ok {
			idx = uint64(len(a))
			d[r.etag] = idx
			a = append(a, r.etag)
		}
		ids = binary.AppendUvarint(ids, idx)
	}
	b := binary.AppendUvarint(nil, uint64(len(a)))
	for _, r := range a {
		b = append(b, r[:]...)
	}
	b = append(b, ids...)
	n, off := binary.Uvarint(b)
	if off <= 0 {
		t.Fatal("reference dictionary count")
	}
	tab, p := b[off:off+int(n)*16], b[off+int(n)*16:]
	for _, r := range rows {
		idx, off := binary.Uvarint(p)
		if off <= 0 || idx >= n {
			t.Fatal("reference index")
		}
		p = p[off:]
		if !bytes.Equal(tab[idx*16:idx*16+16], r.etag[:]) {
			t.Fatal("exact ETag replay")
		}
	}
	if len(p) != 0 {
		t.Fatal("etag trailing")
	}
	return len(b) + 1, len(a)
}
func measureNSIdentity974(t *testing.T, g *nsGen) {
	obj, hist := g.tables()
	for _, tab := range []*nsTable{obj, hist} {
		rows, total, other := collectIdentity974(t, tab)
		if len(rows) == 0 {
			continue
		}
		uuid := modelUUID974(t, rows)
		etag, distinct := modelETag974(t, rows)
		raw := 16 * len(rows)
		chosenUUID, chosenETag := min(raw, uuid), min(raw, etag)
		t.Logf("ns974 hist=%t rows=%d other=%d actual_payload_bytes=%d raw_uuid=%d delta_uuid=%d raw_etag=%d dict_etag=%d distinct_etag=%d selected_field_savings=%d", tab.hist, len(rows), other, total, raw, uuid, raw, etag, distinct, 2*raw-chosenUUID-chosenETag)
	}
}
