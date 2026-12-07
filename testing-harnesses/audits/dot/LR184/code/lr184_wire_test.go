package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const lr184MaxRows = 1 << 20
const lr184MaxWire = 16 << 20

func lr184AppendRow(out []byte, r syncChunkDescriptor, fixed bool) ([]byte, error) {
	s, e := decodeHexSHA256(r.SHA256)
	if e != nil || r.Length <= 0 || r.Length > maxSyncChunkBytes {
		return nil, errors.New("invalid descriptor row")
	}
	out = append(out, s[:]...)
	if fixed {
		return binary.LittleEndian.AppendUint32(out, uint32(r.Length)), nil
	}
	return binary.AppendUvarint(out, uint64(r.Length)), nil
}

func lr184EncodeRows(rows []syncChunkDescriptor, kind byte) ([]byte, error) {
	if len(rows) > lr184MaxRows || kind > 3 {
		return nil, errors.New("unsupported row count or codec")
	}
	var out []byte
	if kind < 2 {
		out = make([]byte, 1, min(lr184MaxWire, 9+36*len(rows)))
		out[0] = kind
	} else {
		out = []byte{kind}
	}
	out = binary.AppendUvarint(out, uint64(len(rows)))
	if kind < 2 {
		for _, r := range rows {
			var e error
			out, e = lr184AppendRow(out, r, kind == 0)
			if e != nil {
				return nil, e
			}
		}
	} else {
		keys := map[syncChunkDescriptor]int{}
		codes := make([]int, len(rows))
		var dictionary []syncChunkDescriptor
		for i, r := range rows {
			j, ok := keys[r]
			if !ok {
				j = len(dictionary)
				keys[r] = j
				dictionary = append(dictionary, r)
			}
			codes[i] = j
		}
		out = binary.AppendUvarint(out, uint64(len(dictionary)))
		for _, r := range dictionary {
			var e error
			out, e = lr184AppendRow(out, r, false)
			if e != nil {
				return nil, e
			}
		}
		for i := 0; i < len(codes); {
			j := i + 1
			if kind == 3 {
				for j < len(codes) && codes[j] == codes[i] {
					j++
				}
			}
			out = binary.AppendUvarint(out, uint64(codes[i]))
			if kind == 3 {
				out = binary.AppendUvarint(out, uint64(j-i))
			}
			i = j
		}
	}
	if len(out) > lr184MaxWire {
		return nil, errors.New("row frame exceeds preview cap")
	}
	return out, nil
}

type lr184Cursor struct {
	buf []byte
	bad bool
}

func (r *lr184Cursor) take(n int) []byte {
	if n < 0 || n > len(r.buf) {
		r.bad = true
		return nil
	}
	p := r.buf[:n]
	r.buf = r.buf[n:]
	return p
}
func (r *lr184Cursor) u() uint64 {
	v, n := binary.Uvarint(r.buf)
	if n <= 0 || n != max(1, (bits.Len64(v)+6)/7) {
		r.bad = true
		return 0
	}
	r.buf = r.buf[n:]
	return v
}
func (r *lr184Cursor) row(fixed bool) syncChunkDescriptor {
	d := r.take(32)
	if d == nil {
		return syncChunkDescriptor{}
	}
	var n uint64
	if fixed {
		v := r.take(4)
		if v == nil {
			return syncChunkDescriptor{}
		}
		n = uint64(binary.LittleEndian.Uint32(v))
	} else {
		n = r.u()
	}
	if n == 0 || n > maxSyncChunkBytes {
		r.bad = true
		return syncChunkDescriptor{}
	}
	return syncChunkDescriptor{SHA256: hex.EncodeToString(d), Length: int64(n)}
}

func lr184DecodeRows(data []byte) ([]syncChunkDescriptor, error) {
	if len(data) == 0 || len(data) > lr184MaxWire || data[0] > 3 {
		return nil, errors.New("invalid row header")
	}
	kind := data[0]
	r := lr184Cursor{buf: data[1:]}
	n := r.u()
	if r.bad || n > lr184MaxRows {
		return nil, errors.New("invalid row count")
	}
	if kind < 2 && n > uint64(len(r.buf)/33) {
		return nil, errors.New("truncated row count")
	}
	out := make([]syncChunkDescriptor, int(n))
	if kind < 2 {
		for i := range out {
			out[i] = r.row(kind == 0)
			if r.bad {
				break
			}
		}
	} else {
		d := r.u()
		if r.bad || d > n || d > uint64(len(r.buf)/33) {
			return nil, errors.New("invalid dictionary count")
		}
		dict := make([]syncChunkDescriptor, int(d))
		for i := range dict {
			dict[i] = r.row(false)
			if r.bad {
				break
			}
		}
		for at := 0; at < len(out) && !r.bad; {
			id := r.u()
			run := uint64(1)
			if kind == 3 {
				run = r.u()
			}
			if r.bad || id >= d || run == 0 || run > uint64(len(out)-at) {
				r.bad = true
				break
			}
			for j := 0; j < int(run); j++ {
				out[at+j] = dict[id]
			}
			at += int(run)
		}
	}
	if r.bad || len(r.buf) != 0 {
		return nil, errors.New("invalid row body or trailing bytes")
	}
	return out, nil
}

func lr184Metadata(rows []syncChunkDescriptor) syncObjectDescriptor {
	d := syncObjectDescriptor{Protocol: zeros3SyncProtocolVersion, CDC: zeros3SyncCDCFormat, Hash: zeros3SyncHashAlgorithm, Bucket: "b", Key: "source/descriptor.x", VersionID: "lab-verified-version", ObjectSHA256: strings.Repeat("a", 64), ETag: strings.Repeat("e", 32), ContentType: "application/octet-stream", Metadata: map[string]string{"x-provenance": "deterministic fixtures"}, Chunks: rows}
	for _, r := range rows {
		d.Size += r.Length
	}
	return d
}

func lr184RawEnvelope(meta, rows []byte) []byte {
	out := make([]byte, 0, 16+len(meta)+len(rows))
	out = append(out, "Z3D184"...)
	out = binary.AppendUvarint(out, uint64(len(meta)))
	out = append(out, meta...)
	return append(out, rows...)
}

func lr184FromRawEnvelope(data []byte) (syncObjectDescriptor, error) {
	var out syncObjectDescriptor
	if len(data) > lr184MaxWire || !bytes.HasPrefix(data, []byte("Z3D184")) {
		return out, errors.New("invalid envelope")
	}
	r := lr184Cursor{buf: data[6:]}
	size := r.u()
	if r.bad || size == 0 || size > uint64(len(r.buf)) {
		return out, errors.New("invalid metadata size")
	}
	meta := r.take(int(size))
	if err := json.Unmarshal(meta, &out); err != nil {
		return out, err
	}
	if err := validateSyncProtocolFields(out.Protocol, out.CDC, out.Hash); err != nil {
		return out, err
	}
	if len(out.Chunks) != 0 || out.Bucket == "" || out.Key == "" {
		return out, errors.New("invalid metadata projection")
	}
	rows, err := lr184DecodeRows(r.buf)
	if err != nil {
		return out, err
	}
	var total int64
	for _, row := range rows {
		total += row.Length
	}
	if total != out.Size {
		return out, errors.New("row lengths disagree with total")
	}
	out.Chunks = rows
	return out, nil
}

func lr184Gzip(raw []byte) ([]byte, error) {
	var b bytes.Buffer
	w, e := gzip.NewWriterLevel(&b, gzip.BestSpeed)
	if e != nil {
		return nil, e
	}
	if _, e = w.Write(raw); e != nil {
		return nil, e
	}
	if e = w.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}
func lr184FromGzip(data []byte) ([]byte, error) {
	r, e := gzip.NewReader(bytes.NewReader(data))
	if e != nil {
		return nil, e
	}
	defer r.Close()
	b, e := io.ReadAll(io.LimitReader(r, lr184MaxWire+1))
	if len(b) > lr184MaxWire {
		return nil, errors.New("expanded JSON exceeds preview cap")
	}
	return b, e
}
func lr184Fixture(n int, kind string) []syncChunkDescriptor {
	out, pool := make([]syncChunkDescriptor, n), make([]syncChunkDescriptor, n)
	for i := range pool {
		d := sha256.Sum256(fmt.Appendf(nil, "LR184 chunk %d validated digest", i))
		pool[i] = syncChunkDescriptor{SHA256: hex.EncodeToString(d[:]), Length: int64(8192 + (i*733)%104857)}
	}
	for i := range out {
		j := i
		switch kind {
		case "repeat16":
			j = i % max(1, n/16)
		case "runs16":
			j = i / 16
		case "mostly":
			if i%4 != 0 {
				j = i % 32
			}
		case "one":
			j = 0
		}
		out[i] = pool[j]
	}
	return out
}
func lr184NativeFixture(t *testing.T, repeat bool) []syncChunkDescriptor {
	t.Helper()
	f := filepath.Join(t.TempDir(), "input")
	rng := rand.New(rand.NewSource(184))
	var b []byte
	if repeat {
		seed := make([]byte, 512<<10)
		_, _ = rng.Read(seed)
		b = bytes.Repeat(seed, 16)
	} else {
		b = make([]byte, 8<<20)
		_, _ = rng.Read(b)
	}
	if e := os.WriteFile(f, b, 0600); e != nil {
		t.Fatal(e)
	}
	r, total, e := scanLocalFileForSync(f)
	if e != nil || total != int64(len(b)) {
		t.Fatal(e, total)
	}
	out := make([]syncChunkDescriptor, len(r))
	for i, c := range r {
		out[i] = syncChunkDescriptor{SHA256: c.SHA256, Length: c.Length}
	}
	return out
}

func lr184Check(t *testing.T, n string, rows []syncChunkDescriptor) {
	t.Helper()
	// Use logical size of the real object, not 0, for complete fixed headers.
	top := lr184Metadata(rows)
	top.Chunks = []syncChunkDescriptor{}
	meta, e := json.Marshal(top)
	if e != nil {
		t.Fatal(e)
	}
	raw, e := json.Marshal(lr184Metadata(rows))
	if e != nil {
		t.Fatal(e)
	}
	gz, e := lr184Gzip(raw)
	if e != nil {
		t.Fatal(e)
	}
	plain, e := lr184FromGzip(gz)
	if e != nil || !bytes.Equal(plain, raw) {
		t.Fatal("gzip baseline parity", n, e)
	}
	original := make(map[syncChunkDescriptor]bool)
	for _, r := range rows {
		original[r] = true
	}
	for k := byte(0); k < 4; k++ {
		wire, e := lr184EncodeRows(rows, k)
		if e != nil {
			t.Fatal(n, k, e)
		}
		got, e := lr184DecodeRows(wire)
		if e != nil || !reflect.DeepEqual(got, rows) {
			t.Fatal(n, k, len(got), len(rows), e)
		}
		if _, e = lr184DecodeRows(append(bytes.Clone(wire), 0)); e == nil {
			t.Fatal(n, k, "trailing accepted")
		}
		if _, e = lr184DecodeRows(wire[:len(wire)-1]); e == nil {
			t.Fatal(n, k, "truncation accepted")
		}
		complete := lr184RawEnvelope(meta, wire)
		decoded, e := lr184FromRawEnvelope(complete)
		if e != nil || !reflect.DeepEqual(decoded, lr184Metadata(rows)) {
			t.Fatal(n, k, "envelope mismatch", e)
		}
		enc, e := json.Marshal(struct {
			Meta json.RawMessage `json:"meta"`
			Rows []byte          `json:"binary_rows"`
		}{meta, wire})
		if e != nil {
			t.Fatal(e)
		}
		fmt.Printf("LR184 %s %d %d %d %d %d %d\n", n, len(rows), len(original), k, len(raw), len(gz), len(complete))
		fmt.Printf("LR184_BASE64 %s %d %d\n", n, k, len(enc))
	}
}
func TestLR184RowEnvelope(t *testing.T) {
	for _, n := range []int{0, 128, 4096, 16384} {
		for _, kind := range []string{"unique", "repeat16", "runs16", "mostly", "one"} {
			if n == 0 && kind != "unique" {
				continue
			}
			lr184Check(t, fmt.Sprintf("%s-%d", kind, n), lr184Fixture(n, kind))
		}
	}
	lr184Check(t, "native-random", lr184NativeFixture(t, false))
	lr184Check(t, "native-repeat", lr184NativeFixture(t, true))
}

// Mutate payload bytes of small bounded generated frames while preserving
// the row count header. A successful decode must be re-encodable exactly.
func FuzzLR184BoundedRows(f *testing.F) {
	seed := lr184Fixture(128, "runs16")
	frames := make([][]byte, 4)
	for k := range frames {
		frames[k], _ = lr184EncodeRows(seed, byte(k))
	}
	f.Add(uint8(0), uint16(10), []byte{1, 2, 3})
	f.Add(uint8(3), uint16(40), []byte{0, 0xff, 0xff})
	f.Fuzz(func(t *testing.T, method uint8, offset uint16, suffix []byte) {
		if len(suffix) > 256 {
			return
		}
		k := method % 4
		c := bytes.Clone(frames[k])
		off := 3 + int(offset)%max(1, len(c)-3)
		copy(c[off:], suffix)
		if offset%4 == 0 {
			c = c[:off]
		}
		out, e := lr184DecodeRows(c)
		if e != nil {
			return
		}
		rep, e := lr184EncodeRows(out, k)
		if e != nil {
			t.Fatal(e)
		}
		d, e := lr184DecodeRows(rep)
		if e != nil || !reflect.DeepEqual(d, out) {
			t.Fatal("row roundtrip", e)
		}
	})
}

var lr184Sink syncObjectDescriptor

func BenchmarkLR184CompleteDecode(b *testing.B) {
	for _, n := range []int{4096, 16384} {
		for _, shape := range []string{"unique", "repeat16", "runs16"} {
			rows := lr184Fixture(n, shape)
			descriptor := lr184Metadata(rows)
			raw, e := json.Marshal(descriptor)
			if e != nil {
				b.Fatal(e)
			}
			gz, e := lr184Gzip(raw)
			if e != nil {
				b.Fatal(e)
			}
			descriptor.Chunks = []syncChunkDescriptor{}
			meta, _ := json.Marshal(descriptor)
			encoded := make([][]byte, 4)
			for k := range encoded {
				frame, e := lr184EncodeRows(rows, byte(k))
				if e != nil {
					b.Fatal(e)
				}
				encoded[k] = lr184RawEnvelope(meta, frame)
			}
			for _, arm := range []int{-3, -2, 0, 1, 2, 3, -1} {
				b.Run(fmt.Sprintf("%d/%s/%d", n, shape, arm), func(b *testing.B) {
					b.ReportAllocs()
					for range b.N {
						var d syncObjectDescriptor
						var e error
						switch arm {
						case -3, -1:
							d, e = nativeObjectDescription(nativeBatchItem{Status: 200, Body: raw}, nativeBatchObject{Bucket: "b", Key: "source/descriptor.x"})
						case -2:
							var plain []byte
							plain, e = lr184FromGzip(gz)
							if e == nil {
								d, e = nativeObjectDescription(nativeBatchItem{Status: 200, Body: plain}, nativeBatchObject{Bucket: "b", Key: "source/descriptor.x"})
							}
						default:
							d, e = lr184FromRawEnvelope(encoded[arm])
						}
						if e != nil || len(d.Chunks) != n {
							b.Fatal(n, arm, e)
						}
						lr184Sink = d
					}
				})
			}
		}
	}
}

var lr184Bytes []byte

func BenchmarkLR184CompleteEncode(b *testing.B) {
	for _, shape := range []string{"unique", "repeat16", "runs16"} {
		rows := lr184Fixture(16384, shape)
		full := lr184Metadata(rows)
		project := full
		project.Chunks = []syncChunkDescriptor{}
		for _, arm := range []int{-3, -2, -4, 0, 1, 2, 3, -1} {
			b.Run(fmt.Sprintf("16384/%s/%d", shape, arm), func(b *testing.B) {
				b.ReportAllocs()
				var cachedGzip *gzip.Writer
				if arm == -4 {
					var e error
					cachedGzip, e = gzip.NewWriterLevel(io.Discard, gzip.BestSpeed)
					if e != nil {
						b.Fatal(e)
					}
					b.ResetTimer()
				}
				for range b.N {
					var e error
					switch arm {
					case -3, -1:
						lr184Bytes, e = json.Marshal(full)
					case -2:
						var raw []byte
						raw, e = json.Marshal(full)
						if e == nil {
							lr184Bytes, e = lr184Gzip(raw)
						}
					case -4:
						raw, problem := json.Marshal(full)
						if problem != nil {
							b.Fatal(problem)
						}
						w := new(bytes.Buffer)
						cachedGzip.Reset(w)
						if _, e = cachedGzip.Write(raw); e == nil {
							e = cachedGzip.Close()
						}
						lr184Bytes = w.Bytes()
					default:
						var frame, meta []byte
						frame, e = lr184EncodeRows(rows, byte(arm))
						if e == nil {
							meta, e = json.Marshal(project)
						}
						if e == nil {
							lr184Bytes = lr184RawEnvelope(meta, frame)
						}
					}
					if e != nil {
						b.Fatal(e)
					}
				}
			})
		}
	}
}
