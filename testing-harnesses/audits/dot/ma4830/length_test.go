package portable

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"math/rand/v2"
	"runtime"
	"strconv"
	"testing"
	"time"
	"unicode/utf8"
)

// The pinned encoder uses encoding/json with EscapeHTML enabled.
func canonicalQuotedSize(s string) int {
	n := len(s) + 2
	for i := 0; i < len(s); {
		c := s[i]
		switch c {
		case '"', '\\', '\b', '\f', '\n', '\r', '\t':
			n++
		case '<', '>', '&':
			n += 5
		default:
			if c < 0x20 {
				n += 5
			} else if c >= utf8.RuneSelf {
				r, k := utf8.DecodeRuneInString(s[i:])
				if k == 1 {
					// Invalid input is not expected in paged rows.
					// Keep the actual stdlib's replacement representation
					// for arbitrary codec tests or fallback inputs.
					wire, _ := json.Marshal(s)
					return len(wire)
				} else if r == '\u2028' || r == '\u2029' {
					n += 3
				}
				i += k
				continue
			}
		}
		i++
	}
	return n
}

func quoteCertified(b []byte, s string) []byte {
	b = append(b, '"')
	b = append(b, s...)
	return append(b, '"')
}

// For this branch the paged decoder has already validated the UUID and
// written the 32-byte digest through hex.EncodeToString. No new acceptance
// rule is inferred here. All other fields follow the stock escaping path.
func appendCertifiedRow(b []byte, e *snapshotEntryV1) []byte {
	b = append(b, `{"key":`...)
	b = appendSnapJSONString(b, e.Key)
	b = append(b, `,"manifest_uuid":`...)
	b = quoteCertified(b, e.ManifestUUID)
	b = append(b, `,"manifest_sha256":`...)
	b = quoteCertified(b, e.ManifestSHA256)
	b = append(b, `,"size":`...)
	b = strconv.AppendInt(b, e.Size, 10)
	b = append(b, `,"etag":`...)
	b = appendSnapJSONString(b, e.ETag)
	b = append(b, `,"content_type":`...)
	b = appendSnapJSONString(b, e.ContentType)
	return append(b, '}')
}
func compactPortableSHA(d snapshotDescriptorV1, certified bool) ([32]byte, error) {
	var zero [32]byte
	if d.Entries == nil {
		return boundedPortableSHA(d)
	}
	head := d
	head.Entries = nil
	b, err := appendSnapshotJSON(nil, head)
	if err != nil {
		return zero, err
	}
	if !bytes.HasSuffix(b, []byte("null}")) {
		return zero, fmt.Errorf("missing typed inventory trailer")
	}
	b = b[:len(b)-5]
	total := len(b) + 3
	for i := range d.Entries {
		if i > 0 {
			total++
		}
		e := &d.Entries[i]
		n := len(`{"key":,"manifest_uuid":,"manifest_sha256":,"size":,"etag":,"content_type":}`)
		n += canonicalQuotedSize(e.Key) + canonicalQuotedSize(e.ETag) + canonicalQuotedSize(e.ContentType)
		if certified {
			n += len(e.ManifestUUID) + len(e.ManifestSHA256) + 4
		} else {
			n += canonicalQuotedSize(e.ManifestUUID) + canonicalQuotedSize(e.ManifestSHA256)
		}
		var sz [24]byte
		n += len(strconv.AppendInt(sz[:0], e.Size, 10))
		if n > maxSnapshotPayload-total {
			return zero, fmt.Errorf("portable payload exceeds bound")
		}
		total += n
	}
	if total > maxSnapshotPayload {
		return zero, fmt.Errorf("portable payload exceeds bound")
	}
	var hdr [snapshotHeaderSize]byte
	copy(hdr[:4], snapshotMagic)
	binary.BigEndian.PutUint16(hdr[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(hdr[6:10], uint32(total))
	sha := sha256.New()
	crc := crc32.New(castagnoliTable)
	w := bufio.NewWriterSize(io.MultiWriter(sha, crc), 32<<10)
	w.Write(hdr[:])
	w.Write(b)
	w.WriteByte('[')
	var row []byte
	for i := range d.Entries {
		if i > 0 {
			w.WriteByte(',')
		}
		if certified {
			row = appendCertifiedRow(row[:0], &d.Entries[i])
		} else {
			row = appendPortableRow(row[:0], &d.Entries[i])
		}
		w.Write(row)
	}
	w.WriteString("]}")
	if err := w.Flush(); err != nil {
		return zero, err
	}
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc.Sum32())
	sha.Write(tail[:])
	copy(zero[:], sha.Sum(nil))
	return zero, nil
}

func TestMA4830ExactQuoteLength(t *testing.T) {
	check := func(s string) {
		b, e := json.Marshal(s)
		if e != nil || len(b) != canonicalQuotedSize(s) {
			t.Fatalf("wrong encoded length for %x: %d vs %d", s, len(b), canonicalQuotedSize(s))
		}
	}
	for a := 0; a < 256; a++ {
		for b := 0; b < 256; b++ {
			check(string([]byte{byte(a), byte(b)}))
		}
	}
	r := rand.New(rand.NewPCG(31, 67))
	for range 8192 {
		b := make([]byte, r.IntN(129))
		for i := range b {
			b[i] = byte(r.Uint32())
		}
		check(string(b))
	}
	for _, s := range []string{"\u2028\u2029", "é/\n\t日🍏\r", "\x00\b\f\x1f <&>\\\"", ""} {
		check(s)
	}
	for mode := range 3 {
		d := testDescriptor(800, mode)
		full, e := encodeSnapshotDescriptor(d)
		if e != nil {
			t.Fatal(e)
		}
		for _, certified := range []bool{false, true} {
			got, e := compactPortableSHA(d, certified)
			if e != nil || got != sha256.Sum256(full) {
				t.Fatalf("portable identity mutated mode=%d certified=%t err=%v", mode, certified, e)
			}
		}
		d.Entries[0].ManifestUUID = "untrusted\"value"
		d.Entries[0].ManifestSHA256 = "escaped<>key"
		full, e = encodeSnapshotDescriptor(d)
		if e != nil {
			t.Fatal(e)
		}
		got, e := compactPortableSHA(d, false)
		if e != nil || got != sha256.Sum256(full) {
			t.Fatal("generic path changed the digest", e)
		}
	}
}
func TestMA4830ExactLengthCost(t *testing.T) {
	for mode := range 3 {
		d := testDescriptor(70000, mode)
		var want [32]byte
		for trial := range 4 {
			for k := range 4 {
				arm := (trial + k) % 4
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var sum [32]byte
				var e error
				switch arm {
				case 0:
					var whole []byte
					whole, e = encodeSnapshotDescriptor(d)
					sum = sha256.Sum256(whole)
				case 1:
					sum, e = boundedPortableSHA(d)
				case 2:
					sum, e = compactPortableSHA(d, false)
				case 3:
					sum, e = compactPortableSHA(d, true)
				}
				elapsed := time.Since(start).Nanoseconds()
				runtime.ReadMemStats(&b)
				if e != nil {
					t.Fatal(e)
				}
				if want == [32]byte{} {
					want = sum
				}
				if want != sum {
					t.Fatal("wrong portable digest", mode, trial, arm)
				}
				t.Logf("MA4830 mode=%d round=%d arm=%d hash_ns=%d allocated=%d digest=%x", mode, trial, arm, elapsed, b.TotalAlloc-a.TotalAlloc, sum)
			}
		}
	}
}
