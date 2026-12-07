package lr201

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"runtime"
	"strings"
	"testing"
	"time"
)

type rowWindow201 struct {
	frame   []byte
	logical int
	comma   bool
}

func (w *rowWindow201) Write(b []byte) (int, error) {
	// Retain all encoding semantics from encoding/json, only remove the
	// exact framing of each Encoder.Encode call for a nonempty row slice.
	if len(b) < 4 || b[0] != '[' || b[len(b)-2] != ']' || b[len(b)-1] != '\n' {
		return 0, errors.New("unexpected chunk encoding")
	}
	bdy := b[1 : len(b)-2]
	w.logical += len(bdy)
	if w.comma {
		w.logical++
	}
	if w.logical+2 > maxSnapshotPayload {
		w.frame = nil
	} else if w.frame != nil {
		if w.comma {
			w.frame = append(w.frame, ',')
		}
		w.frame = append(w.frame, bdy...)
	}
	w.comma = true
	return len(b), nil
}
func encodeWindows201(d snapshotDescriptorV1, hint, window int) ([]byte, error) {
	if len(d.Entries) == 0 {
		return encodeSnapshotDescriptor(d)
	}
	head := d
	head.Entries = nil
	h, e := json.Marshal(head)
	if e != nil {
		return nil, e
	}
	pre, ok := bytes.CutSuffix(h, []byte(`"entries":null}`))
	if !ok {
		return nil, errors.New("unexpected descriptor field layout")
	}
	pre = append(pre, []byte(`"entries":[`)...)
	w := rowWindow201{frame: make([]byte, snapshotHeaderSize, max(snapshotHeaderSize+len(pre)+6, hint)), logical: len(pre)}
	w.frame = append(w.frame, pre...)
	enc := json.NewEncoder(&w)
	for i := 0; i < len(d.Entries); i += window {
		if e := enc.Encode(d.Entries[i:min(i+window, len(d.Entries))]); e != nil {
			return nil, e
		}
	}
	w.logical += 2
	if w.logical > maxSnapshotPayload {
		return nil, fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d", w.logical, maxSnapshotPayload)
	}
	w.frame = append(w.frame, ']', '}')
	he := snapshotHeader178(w.logical)
	copy(w.frame, he[:])
	return binary.BigEndian.AppendUint32(w.frame, crc32.Checksum(w.frame, castagnoliTable)), nil
}
func TestLR201Windows(t *testing.T) {
	for _, typ := range []string{"plain", "escaped", "long-tail"} {
		for _, size := range []int{32768, 131072} {
			dt := snapshotDescriptorV1{SnapshotFormatVersion: 1, SnapshotID: "00000000-0000-7000-8000-000000000201", CreatedAt: time.Unix(42, 7).UTC(), SourceBucket: "fixture", Entries: make([]snapshotEntryV1, size)}
			for i := range dt.Entries {
				key := fmt.Sprintf("path/%08d", i)
				if typ == "escaped" {
					key += "/<part>& \" \u2028\u2029/\xFF"
				}
				if typ == "long-tail" && i%257 == 0 {
					key += "/" + strings.Repeat("x", 3000)
				}
				dt.Entries[i] = snapshotEntryV1{Key: key, ManifestUUID: dt.SnapshotID, ManifestSHA256: strings.Repeat("a", 64), Size: 8192, ETag: "etag", ContentType: "application/test"}
			}
			want, e := encodeSnapshotDescriptor(dt)
			if e != nil {
				t.Fatal(e)
			}
			for it, win := range []int{0, 256, 1024, 4096, -1024, 4096, 0, 1024, 256, -1024, 1024, 256, 0, 4096, -1024} {
				runtime.GC()
				runtime.GC()
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				start := time.Now()
				var got []byte
				var e error
				if win == 0 {
					got, e = encodeSnapshotDescriptor(dt)
				} else {
					hint := len(want) + 128
					width := win
					if win < 0 {
						hint = len(want) * 9 / 10 // controlled prediction miss
						width = -win
					}
					got, e = encodeWindows201(dt, hint, width)
				}
				dur := time.Since(start).Microseconds()
				runtime.ReadMemStats(&b)
				if e != nil || !bytes.Equal(got, want) {
					t.Fatal(typ, size, win, e, len(got), len(want))
				}
				t.Logf("LR201 %s %d win %d rep %d wire %d elapsed_us %d allocated_B %d", typ, size, win, it, len(want), dur, b.TotalAlloc-a.TotalAlloc)
			}
		}
	}
	for _, d := range []snapshotDescriptorV1{{}, {Entries: []snapshotEntryV1{}}, {CreatedAt: time.Date(10000, 1, 1, 0, 0, 0, 0, time.UTC), Entries: []snapshotEntryV1{{Key: "t"}}}} {
		want, e := encodeSnapshotDescriptor(d)
		got, f := encodeWindows201(d, 1024, 256)
		if !bytes.Equal(got, want) || fmt.Sprint(e) != fmt.Sprint(f) {
			t.Fatal("control mismatch", e, f)
		}
	}
}
