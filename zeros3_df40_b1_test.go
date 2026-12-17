//go:build df40cost

package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"os"
	"testing"
)

// TestDF40B1Screen transcodes a store's logical journal (sealed or not) into
// candidate active-frame encodings and reports raw and sealed (256 KiB,
// level 6 DEFLATE) bytes per frame. It decides B1 before any engine change.
//
//	DF40_STORE   store directory to read (unchanged)
func TestDF40B1Screen(t *testing.T) {
	dir := os.Getenv("DF40_STORE")
	if dir == "" {
		t.Skip("set DF40_STORE")
	}
	var format storeFormat
	b, err := os.ReadFile(dir + "/FORMAT.json")
	mustOK(t, err)
	mustOK(t, json.Unmarshal(b, &format))
	jl, err := openJournalLog(dir, format.StoreID)
	mustOK(t, err)
	fi, err := jl.Stat()
	mustOK(t, err)
	raw := make([]byte, fi.Size())
	_, err = jl.ReadAt(raw, 0)
	mustOK(t, err)
	type root struct {
		uuid, sha, etag, ct, vid string
		size                     int64
	}
	cur := map[string]root{}
	variants := map[string]*bytes.Buffer{"json": {}, "zjp1": {}, "zjp1-backref": {}}
	frame := func(w *bytes.Buffer, typ byte, seq uint64, p []byte) {
		var h [journalHeaderSize]byte
		copy(h[:], "ZSJ1")
		binary.BigEndian.PutUint16(h[4:], 1)
		h[6] = typ
		binary.BigEndian.PutUint64(h[8:], seq)
		binary.BigEndian.PutUint32(h[16:], uint32(len(p)))
		body := append(h[:], p...)
		w.Write(body)
		w.Write(binary.BigEndian.AppendUint32(nil, crc32.Checksum(body, castagnoliTable)))
	}
	var puts, compactPuts, prevs, backrefs int
	_, applyErr, err := scanJournalRange(bytes.NewReader(raw), 0, int64(len(raw)), 0, true, func(r journalRecord) error {
		frame(variants["json"], r.recType, r.seq, r.payload)
		if r.recType != recordTypePutObjectRootV2 {
			frame(variants["zjp1"], r.recType, r.seq, r.payload)
			frame(variants["zjp1-backref"], r.recType, r.seq, r.payload)
			return nil
		}
		puts++
		var p journalPutPayloadV2
		if err := json.Unmarshal(r.payload, &p); err != nil {
			return err
		}
		k := p.Bucket + "\x00" + p.Key
		sum, err := decodeHexSHA256(p.ManifestSHA256)
		if err != nil {
			return err
		}
		enc := encodeJournalBinPut(p, sum)
		if enc == nil {
			enc = r.payload
		} else {
			compactPuts++
		}
		frame(variants["zjp1"], r.recType, r.seq, enc)
		br := enc
		if p.Previous != nil {
			prevs++
			if c, ok := cur[k]; ok && c.uuid == p.Previous.ManifestUUID && c.sha == p.Previous.ManifestSHA256 && c.etag == p.Previous.ETag && c.ct == p.Previous.ContentType && c.size == p.Previous.Size {
				backrefs++
				q := p
				q.Previous = nil
				if e := encodeJournalBinPut(q, sum); e != nil {
					// back-reference: flag byte 2 + archive time (12 B budget)
					br = append(e[:len(e)-1], 2)
					if u, ok := nsParseUUID(p.Previous.VersionID); ok {
						br = append(br, u[:]...)
					} else {
						br = append(br, p.Previous.VersionID...)
					}
					br = binary.AppendVarint(br, p.Previous.ArchivedAt.Unix())
					br = binary.AppendUvarint(br, uint64(p.Previous.ArchivedAt.Nanosecond()))
				}
			}
		}
		frame(variants["zjp1-backref"], r.recType, r.seq, br)
		cur[k] = root{p.ManifestUUID, hex.EncodeToString(sum[:]), p.ETag, p.ContentType, p.VersionID, p.Size}
		return nil
	})
	mustOK(t, err)
	mustOK(t, applyErr)
	if !bytes.Equal(variants["json"].Bytes(), raw) {
		t.Fatal("re-framing the original stream is not byte-identical")
	}
	out := map[string]any{"store": dir, "frames_bytes": len(raw), "puts": puts, "compact_puts": compactPuts, "previous": prevs, "backref_eligible": backrefs}
	for name, w := range variants {
		r := w.Bytes()
		stored := 0
		for start := 0; start < len(r); {
			end := start
			for end < len(r) && (end == start || end-start < sealBlockTarget) {
				n := int(binary.BigEndian.Uint32(r[end+16:]))
				end += journalHeaderSize + n + 4
			}
			var c bytes.Buffer
			fw, _ := flate.NewWriter(&c, 6)
			fw.Write(r[start:end])
			fw.Close()
			stored += c.Len()
			start = end
		}
		out[name] = map[string]any{"raw": len(r), "sealed": stored, "raw_per_put_frame": fmt.Sprintf("%.1f", float64(len(r))/float64(puts)), "sealed_ratio": fmt.Sprintf("%.3f", float64(stored)/float64(len(r)))}
	}
	j, _ := json.Marshal(out)
	t.Log(string(j))
	if o := os.Getenv("DF40_OUT"); o != "" {
		f, err := os.OpenFile(o, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		mustOK(t, err)
		f.Write(append(j, '\n'))
		f.Close()
	}
}
