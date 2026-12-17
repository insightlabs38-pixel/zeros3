package portable

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func rowBytes(e *snapshotEntryV1) (int, bool) {
	// Five quoted strings plus the six exact field labels, colon and punctuation.
	n := len(`{"key":,"manifest_uuid":,"manifest_sha256":,"size":,"etag":,"content_type":}`) + 10
	for _, s := range []string{e.Key, e.ManifestUUID, e.ManifestSHA256, e.ETag, e.ContentType} {
		if !snapJSONPlain([]byte(s)) {
			return 0, false
		}
		n += len(s)
	}
	var digits [24]byte
	return n + len(strconv.AppendInt(digits[:0], e.Size, 10)), true
}

func boundedPortableSHA(d snapshotDescriptorV1) ([32]byte, error) {
	var zero [32]byte
	if d.Entries == nil {
		b, e := encodeSnapshotDescriptor(d)
		if e != nil {
			return zero, e
		}
		return sha256.Sum256(b), nil
	}
	head := d
	head.Entries = nil
	b, e := appendSnapshotJSON(nil, head)
	if e != nil {
		return zero, e
	}
	if !bytes.HasSuffix(b, []byte("null}")) {
		return zero, fmt.Errorf("wrong derived empty inventory prefix")
	}
	b = b[:len(b)-5]
	var row []byte
	size := len(b) + 3 // '[' and ']}'
	for i := range d.Entries {
		if i > 0 {
			size++
		}
		n, plain := rowBytes(&d.Entries[i])
		if !plain {
			row = appendPortableRow(row[:0], &d.Entries[i])
			n = len(row)
		}
		if n > maxSnapshotPayload-size {
			return zero, fmt.Errorf("portable payload exceeds bound")
		}
		size += n
	}
	if size > maxSnapshotPayload {
		return zero, fmt.Errorf("portable payload exceeds bound")
	}
	var header [snapshotHeaderSize]byte
	copy(header[:4], snapshotMagic)
	binary.BigEndian.PutUint16(header[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(header[6:10], uint32(size))
	sha := sha256.New()
	crc := crc32.New(castagnoliTable)
	out := bufio.NewWriterSize(io.MultiWriter(sha, crc), 32<<10)
	out.Write(header[:])
	out.Write(b)
	out.WriteByte('[')
	for i := range d.Entries {
		if i > 0 {
			out.WriteByte(',')
		}
		row = appendPortableRow(row[:0], &d.Entries[i])
		out.Write(row)
	}
	out.WriteString("]}")
	if err := out.Flush(); err != nil {
		return zero, err
	}
	var trailer [4]byte
	binary.BigEndian.PutUint32(trailer[:], crc.Sum32())
	sha.Write(trailer[:])
	copy(zero[:], sha.Sum(nil))
	return zero, nil
}

func testDescriptor(n int, mode int) snapshotDescriptorV1 {
	d := snapshotDescriptorV1{SnapshotFormatVersion: 1, SnapshotID: "01234567-89ab-7000-8000-0123456789ab",
		CreatedAt: time.Unix(1710000000, 17).UTC(), SourceBucket: "bucket", SourcePrefix: "p", Entries: make([]snapshotEntryV1, n)}
	for i := range d.Entries {
		key := fmt.Sprintf("p/%08d", i)
		if mode == 2 || mode == 1 && i%32 == 0 {
			key += " /é<&\"\\\n"
		}
		d.Entries[i] = snapshotEntryV1{Key: key, ManifestUUID: "01234567-89ab-7000-8000-0123456789ac",
			ManifestSHA256: strings.Repeat("a", 64), Size: int64(i) * 213, ETag: strings.Repeat("b", 32), ContentType: "text/plain"}
	}
	return d
}
func TestMA4826PortableIdentity(t *testing.T) {
	for _, n := range []int{0, 1, 1234} {
		for mode := range 3 {
			d := testDescriptor(n, mode)
			if n > 0 {
				d.Entries[0].Size = math.MinInt64
				d.Entries[n-1].Size = math.MaxInt64
			}
			for control := range 3 {
				c := d
				if control == 1 {
					c.Entries = nil
				}
				if control == 2 {
					c.CreatedAt = time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC)
				}
				b, e := encodeSnapshotDescriptor(c)
				got, err := boundedPortableSHA(c)
				if (e == nil) != (err == nil) || e == nil && got != sha256.Sum256(b) {
					t.Fatalf("bad portable identity %d/%d/%d: %v %v", n, mode, control, e, err)
				}
			}
		}
	}
}
func TestMA4826PortableCost(t *testing.T) {
	for mode := range 3 {
		d := testDescriptor(70000, mode)
		var want [32]byte
		for r := range 4 {
			for j := range 3 {
				arm := (r + j) % 3
				var beg, end runtime.MemStats
				runtime.GC()
				runtime.ReadMemStats(&beg)
				when := time.Now()
				var sum [32]byte
				var e error
				if arm == 1 {
					sum, e = boundedPortableSHA(d)
				} else {
					var b []byte
					b, e = encodeSnapshotDescriptor(d)
					if e == nil {
						sum = sha256.Sum256(b)
					}
				}
				ns := time.Since(when).Nanoseconds()
				runtime.ReadMemStats(&end)
				if e != nil {
					t.Fatal(e)
				}
				if want == [32]byte{} {
					want = sum
				}
				if sum != want {
					t.Fatal("digest differs", mode, r, arm)
				}
				t.Logf("MA4826 mode=%d round=%d arm=%d hash_ns=%d allocated=%d digest=%x", mode, r, arm, ns, end.TotalAlloc-beg.TotalAlloc, sum)
			}
		}
	}
}
