package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type h310pointer struct {
	run, block, off int
	prior           uint64
}
type h310run struct {
	s   *sealSegRef
	idx []sealIndexEntry
}
type h310index struct {
	runs  []h310run
	bySeq map[uint64]h310pointer
	l     *journalLog
}

func h310ReadRow(data []byte, off int, prev uint64) (journalRecord, int, error) {
	if off < 0 || off >= len(data) {
		return journalRecord{}, 0, fmt.Errorf("row offset")
	}
	b := data[off:]
	typ := b[0]
	d, k := binary.Uvarint(b[1:])
	if k <= 0 || d == 0 {
		return journalRecord{}, 0, fmt.Errorf("row seq")
	}
	l, n := binary.Uvarint(b[1+k:])
	if n <= 0 || l > uint64(len(b)-1-k-n) {
		return journalRecord{}, 0, fmt.Errorf("row size")
	}
	return journalRecord{recType: typ, seq: prev + d, payload: b[1+k+n : 1+k+n+int(l)]}, off + 1 + k + n + int(l), nil
}
func h310Archive(rec journalRecord) (string, *historyVersionEntry, error) {
	var key string
	var p journalArchivedVersionPayload
	var sum [32]byte
	var e error
	switch rec.recType {
	case recordTypeArchivedRow:
		var q journalDeleteObjectPayloadV2
		sum, e = decodeArchivedRow(rec.payload, &q, nil, nil)
		key = nsKey(q.Bucket, q.Key)
		p = q.Archived
	case recordTypePutObjectRootV2:
		var q journalPutPayloadV2
		if journalIsBinPut(rec.payload) {
			_, e = decodeJournalBinPut(rec.payload, &q)
		} else {
			q, e = decodePutV2JSON(rec.payload, nil)
		}
		if e != nil || q.Previous == nil {
			return "", nil, e
		}
		p = *q.Previous
		key = nsKey(q.Bucket, q.Key)
		sum, e = decodeHexSHA256(p.ManifestSHA256)
	case recordTypeDeleteObjectRootV2:
		var q journalDeleteObjectPayloadV2
		if bytes.HasPrefix(rec.payload, []byte(journalBinDelete)) {
			q, e = decodeJournalBinDelete(rec.payload)
		} else {
			q, e = decodeDeleteV2JSON(rec.payload, nil)
		}
		if e != nil {
			return "", nil, e
		}
		p = q.Archived
		key = nsKey(q.Bucket, q.Key)
		sum, e = decodeHexSHA256(p.ManifestSHA256)
	default:
		return "", nil, nil
	}
	if e != nil {
		return "", nil, e
	}
	return key, &historyVersionEntry{versionID: p.VersionID, manifestUUID: p.ManifestUUID, manifestSHA256: sum, size: p.Size, etag: p.ETag, contentType: p.ContentType, archivedAt: p.ArchivedAt, reason: p.Reason, seq: rec.seq}, nil
}
func h310Equal(a, b *historyVersionEntry) bool {
	return a != nil && b != nil && a.seq == b.seq && a.versionID == b.versionID && a.manifestUUID == b.manifestUUID && a.manifestSHA256 == b.manifestSHA256 && a.size == b.size && a.etag == b.etag && a.contentType == b.contentType && a.reason == b.reason && a.archivedAt.Equal(b.archivedAt)
}
func h310Build(t *testing.T, s *Store) *h310index {
	t.Helper()
	l := s.journal.log
	st := l.st.Load()
	if e := st.wait(); e != nil {
		t.Fatal(e)
	}
	v := &h310index{bySeq: map[uint64]h310pointer{}, l: l}
	for _, seg := range st.segs {
		if !seg.meta.Run {
			continue
		}
		idx, e := seg.index(st.desc.Store)
		if e != nil {
			t.Fatal(e)
		}
		ord := len(v.runs)
		v.runs = append(v.runs, h310run{seg, idx})
		prev := seg.meta.FirstSeq - 1
		for i := range idx {
			data, e := l.block(seg, idx, i)
			if e != nil {
				t.Fatal(e)
			}
			end, e := scanRunBlock(data, prev, seg.meta.LastSeq, func(journalRecord) error { return nil })
			if e != nil {
				t.Fatal(e)
			}
			for off := 0; off < len(data); {
				rec, next, e := h310ReadRow(data, off, prev)
				if e != nil {
					t.Fatal(e)
				}
				_, vrow, e := h310Archive(rec)
				if e != nil {
					t.Fatal(e)
				}
				if vrow != nil {
					if _, ok := v.bySeq[rec.seq]; ok {
						t.Fatal("duplicate sequence")
					}
					v.bySeq[rec.seq] = h310pointer{ord, i, off, prev}
				}
				prev, off = rec.seq, next
			}
			if prev != end {
				t.Fatal("native block scan equivalence")
			}
		}
	}
	if len(v.runs) == 0 || len(v.bySeq) == 0 {
		t.Fatal("no native folded archive rows")
	}
	return v
}
func (v *h310index) point(p h310pointer, cold bool) (string, *historyVersionEntry, error) {
	r := v.runs[p.run]
	var data []byte
	var e error
	if cold {
		data, e = decodeSealBlock(r.s.path, r.idx[p.block])
	} else {
		data, e = v.l.block(r.s, r.idx, p.block)
	}
	if e != nil {
		return "", nil, e
	}
	row, _, e := h310ReadRow(data, p.off, p.prior)
	if e != nil {
		return "", nil, e
	}
	return h310Archive(row)
}

type h310key struct {
	key      string
	row      []byte
	versions []*historyVersionEntry
	wire     []byte
}

func h310Encode(t *testing.T, v *h310index, g *nsGen, k h310key) ([]byte, int) {
	t.Helper()
	d := newNSDict(g.strs)
	wire := binary.AppendUvarint(nil, uint64(len(k.versions)))
	hits := 0
	for _, x := range k.versions {
		p, ok := v.bySeq[x.seq]
		u, uok := nsParseUUID(x.versionID)
		if ok && uok {
			key, r, e := v.point(p, false)
			if e != nil || key != k.key || !h310Equal(x, r) {
				t.Fatal("run history identity", e)
			}
			wire = append(wire, 1)
			wire = append(wire, u[:]...)
			for _, n := range []uint64{uint64(p.run), uint64(p.block), uint64(p.off), p.prior} {
				wire = binary.AppendUvarint(wire, n)
			}
			hits++
		} else {
			z, e := d.appendHistory(nil, []*historyVersionEntry{x})
			if e != nil {
				t.Fatal(e)
			}
			check, e := g.decodeHistory(z)
			if e != nil || !h310Equal(x, check[0]) {
				t.Fatal("native fallback payload", e)
			}
			wire = append(wire, 0)
			wire = binary.AppendUvarint(wire, uint64(len(z)))
			wire = append(wire, z...)
		}
	}
	return wire, hits
}
func h310Lookup(t *testing.T, v *h310index, g *nsGen, k h310key, point string, cold bool) []*historyVersionEntry {
	t.Helper()
	b := k.wire
	u := func() uint64 {
		n, k := binary.Uvarint(b)
		if k <= 0 {
			t.Fatal("reference index framing")
		}
		b = b[k:]
		return n
	}
	n := u()
	var out []*historyVersionEntry
	for i := uint64(0); i < n; i++ {
		if len(b) == 0 {
			t.Fatal("reference missing row")
		}
		flag := b[0]
		b = b[1:]
		if flag == 1 {
			if len(b) < 16 {
				t.Fatal("ref uuid")
			}
			id := string(nsAppendUUID(nil, b[:16]))
			b = b[16:]
			p := h310pointer{int(u()), int(u()), int(u()), u()}
			if point != "" && point != id {
				continue
			}
			key, r, e := v.point(p, cold)
			if e != nil || key != k.key || r == nil || r.versionID != id {
				t.Fatal("ref point identity", e)
			}
			out = append(out, r)
		} else if flag == 0 {
			l := u()
			if l > uint64(len(b)) {
				t.Fatal("ref fallback bounds")
			}
			payload := b[:l]
			b = b[l:]
			r, e := g.decodeHistory(payload)
			if e != nil || len(r) != 1 {
				t.Fatal("ref native fallback", e)
			}
			if point == "" || point == r[0].versionID {
				out = append(out, r[0])
			}
		} else {
			t.Fatal("reference flag")
		}
	}
	if len(b) != 0 {
		t.Fatal("reference trailing")
	}
	return out
}
func TestBacklogHistory310(t *testing.T) {
	raw, e := os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_303_ROOT"), "ingest84/corpus/real-cldr-crd-concat"))
	if e != nil {
		t.Fatal(e)
	}
	for _, keys := range []int{128, 512} {
		t.Run(fmt.Sprint(keys), func(t *testing.T) {
			dir := t.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			if e = s.CreateBucket("b"); e != nil {
				t.Fatal(e)
			}
			for gen := 0; gen < 3; gen++ {
				for i := 0; i < 4096; i++ {
					p := (i*7919 + gen*17) % (len(raw) - 1024)
					if _, e = seal199Put(s, "b", fmt.Sprintf("k%04d", i%keys), raw[p:p+512+i%512], "application/octet-stream", nil); e != nil {
						t.Fatal(e)
					}
				}
				s.sealSegments()
				if _, e = s.maintainJournalSeal(1); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.nsConsolidate(true); e != nil {
				t.Fatal(e)
			}
			if e = s.Close(); e != nil {
				t.Fatal(e)
			}
			if _, e = sealJournalStoreFold(dir, false, true, 1); e != nil {
				t.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			v := h310Build(t, s)
			if s.ns.gen == nil {
				t.Fatal("actual checkpoint absent")
			}
			g := s.ns.gen
			var ks []h310key
			var nativeBytes, wireBytes, rows, hits int
			for i := 0; i < keys; i++ {
				k := nsKey("b", fmt.Sprintf("k%04d", i))
				_, p, disk, e := s.histSourceCK(k)
				if e != nil || !disk {
					t.Fatal("actual published checkpoint history", e, disk)
				}
				vs, e := g.decodeHistory(p)
				if e != nil {
					t.Fatal(e)
				}
				entry := h310key{key: k, row: bytes.Clone(p), versions: vs}
				w, nh := h310Encode(t, v, g, entry)
				entry.wire = w
				got := h310Lookup(t, v, g, entry, "", false)
				if len(got) != len(vs) {
					t.Fatal("reference full list length")
				}
				for j := range got {
					if !h310Equal(got[j], vs[j]) {
						t.Fatal("reference exact full list")
					}
				}
				nativeBytes += len(p)
				wireBytes += len(w)
				rows += len(vs)
				hits += nh
				ks = append(ks, entry)
			}
			if hits == 0 {
				t.Fatal("no covered versions")
			}
			wireBytes += len(v.runs) * 32 // one immutable run digest per ordinal, plus explicit pointer geometry.
			t.Logf("keys=%d runs=%d checkpoint_history_rows=%d indexed_rows=%d checkpoint_payload_bytes=%d reference_payload_bytes=%d", keys, len(v.runs), rows, hits, nativeBytes, wireBytes)
			r := rand.New(rand.NewPCG(310, 44))
			type sample struct {
				k  int
				id string
				v  *historyVersionEntry
			}
			var samples []sample
			for i := 0; i < 64; i++ {
				k := r.IntN(len(ks))
				var picked *historyVersionEntry
				for _, x := range ks[k].versions {
					if _, ok := v.bySeq[x.seq]; ok {
						picked = x
						break
					}
				}
				if picked != nil {
					samples = append(samples, sample{k, picked.versionID, picked})
				}
			}
			for _, mode := range []string{"native", "warm", "cold"} {
				at := time.Now()
				for _, x := range samples {
					if mode == "native" {
						z, e := g.decodeHistoryPoint(ks[x.k].row, x.id)
						if e != nil || !h310Equal(x.v, z) {
							t.Fatal("native point", e)
						}
					} else {
						z := h310Lookup(t, v, g, ks[x.k], x.id, mode == "cold")
						if len(z) != 1 || !h310Equal(x.v, z[0]) {
							t.Fatal("reference point")
						}
					}
				}
				t.Logf("keys=%d mode=%s points=%d wall=%s", keys, mode, len(samples), time.Since(at))
			}
			q, e := s.Verify(true)
			if e != nil || !q.OK() {
				t.Fatal("native deep verify", e, q.Issues)
			}
		})
	}
}
