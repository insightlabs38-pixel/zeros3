package main

import (
	"bytes"
	"compress/flate"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"testing"
	"time"
)

// Fixed vocabulary from the manifest schema and HTTP defaults, not trained on evaluation records.
var lr27Dictionary = []byte(`{"manifest_format_version":1,"cdc_format_version":1,"hash_algorithm":"sha256","manifest_uuid":"","total_length":0,"chunks":[{"sha256":"","len":0}],"object_sha256":"","etag":"","content_type":"application/octet-stream","metadata":[{"key":"","value":""}],"created_at":"","version_id":"","verified_ingest":true}`)

func lr27Codec(t *testing.T, samples [][]byte) {
	t.Helper()
	for _, level := range []int{flate.BestSpeed, flate.DefaultCompression} {
		for _, dict := range [][]byte{nil, lr27Dictionary} {
			var buf bytes.Buffer
			var w *flate.Writer
			var e error
			if dict == nil {
				w, e = flate.NewWriter(&buf, level)
			} else {
				w, e = flate.NewWriterDict(&buf, level, dict)
			}
			if e != nil {
				t.Fatal(e)
			}
			var encoded bytes.Buffer
			var r io.ReadCloser
			if dict == nil {
				r = flate.NewReader(&encoded)
			} else {
				r = flate.NewReaderDict(&encoded, dict)
			}
			mutable := r.(flate.Resetter)
			raw, framed, nComp := 0, len(dict), 0
			enc, dec := time.Duration(0), time.Duration(0)
			for _, sample := range samples {
				if len(sample) > 65535 {
					t.Fatal("frame length")
				}
				orig := sha256.Sum256(sample)
				raw += len(sample)
				buf.Reset()
				tick := time.Now()
				w.Reset(&buf)
				_, e = w.Write(sample)
				if e != nil {
					t.Fatal(e)
				}
				if e = w.Close(); e != nil {
					t.Fatal(e)
				}
				enc += time.Since(tick)
				// Flag + uint16 length. A raw frame is available if entropy coding expands.
				if buf.Len() >= len(sample) {
					framed += 3 + len(sample)
					continue
				}
				nComp++
				framed += 3 + buf.Len()
				encoded.Reset()
				encoded.Write(buf.Bytes())
				tick = time.Now()
				if e = mutable.Reset(&encoded, dict); e != nil {
					t.Fatal(e)
				}
				read, e := io.ReadAll(io.LimitReader(r, int64(len(sample)+1)))
				if e != nil {
					t.Fatal(e)
				}
				dec += time.Since(tick)
				if sha256.Sum256(read) != orig {
					t.Fatal("nonidentical decoded manifest")
				}
			}
			if e = r.Close(); e != nil {
				t.Fatal(e)
			}
			t.Logf("LR27CODEC records=%d level=%d dict=%d original=%d framed=%d compressed=%d encodeNS=%d decodeCompressedNS=%d", len(samples), level, len(dict), raw, framed, nComp, enc.Nanoseconds(), dec.Nanoseconds())
		}
	}
	lr27Grouped(t, samples)
}

// Independent block-level control. Store internal uint16 lengths and external
// offset/size index (8B/group), as well as flag and encoded length (5B/group).
// Bounded random read of a record expands the containing group, not the archive.
func lr27Grouped(t *testing.T, samples [][]byte) {
	t.Helper()
	for _, width := range []int{4, 16} {
		var buf bytes.Buffer
		w, e := flate.NewWriter(&buf, flate.DefaultCompression)
		if e != nil {
			t.Fatal(e)
		}
		var input bytes.Buffer
		r := flate.NewReader(&input)
		reset := r.(flate.Resetter)
		var raw, physical, groups, maxRead, totalRead int
		for i := 0; i < len(samples); i += width {
			batch := samples[i:min(i+width, len(samples))]
			var original []byte
			for _, v := range batch {
				if len(v) > 65535 {
					t.Fatal("group record overflow")
				}
				raw += len(v)
				original = binary.LittleEndian.AppendUint16(original, uint16(len(v)))
				original = append(original, v...)
			}
			buf.Reset()
			w.Reset(&buf)
			if _, e = w.Write(original); e != nil {
				t.Fatal(e)
			}
			if e = w.Close(); e != nil {
				t.Fatal(e)
			}
			decoded := original
			physical += 13
			if buf.Len() >= len(original) {
				physical += len(original)
			} else {
				physical += buf.Len()
				input.Reset()
				input.Write(buf.Bytes())
				if e = reset.Reset(&input, nil); e != nil {
					t.Fatal(e)
				}
				decoded, e = io.ReadAll(io.LimitReader(r, int64(len(original)+1)))
				if e != nil {
					t.Fatal(e)
				}
			}
			if !bytes.Equal(original, decoded) {
				t.Fatal("group decode changed")
			}
			maxRead = max(maxRead, len(decoded))
			totalRead += len(decoded) * len(batch)
			for _, v := range batch {
				n := int(binary.LittleEndian.Uint16(decoded))
				if n != len(v) || sha256.Sum256(decoded[2:2+n]) != sha256.Sum256(v) {
					t.Fatal("group record changed")
				}
				decoded = decoded[2+n:]
			}
			if len(decoded) != 0 {
				t.Fatal("unexpected remainder")
			}
			groups++
		}
		if e = r.Close(); e != nil {
			t.Fatal(e)
		}
		t.Logf("LR27GROUP width=%d groups=%d original=%d physical=%d maxExpand=%d averageExpand=%d", width, groups, raw, physical, maxRead, totalRead/len(samples))
	}
}
