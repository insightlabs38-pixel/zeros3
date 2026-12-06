package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"runtime"
	"testing"
	"time"
)

type lr115PageCounts struct{ visits, hits, new, readBytes, writeBytes int }

func lr115Header(n int) (h [snapshotHeaderSize]byte) {
	copy(h[:4], snapshotMagic)
	binary.BigEndian.PutUint16(h[4:6], snapshotFormatVersion)
	binary.BigEndian.PutUint32(h[6:10], uint32(n))
	return
}
func lr115Fallback(p, legacy []byte) []byte {
	if legacy != nil {
		return legacy
	}
	h := lr115Header(len(p))
	out := make([]byte, 0, len(h)+len(p)+4)
	out = append(out, h[:]...)
	out = append(out, p...)
	return binary.BigEndian.AppendUint32(out, crc32.Checksum(out, castagnoliTable))
}
func lr115Digest(p []byte) (digest [32]byte) {
	h := lr115Header(len(p))
	crc := crc32.Update(crc32.Checksum(h[:], castagnoliTable), castagnoliTable, p)
	var tail [4]byte
	binary.BigEndian.PutUint32(tail[:], crc)
	d := sha256.New()
	d.Write(h[:])
	d.Write(p)
	d.Write(tail[:])
	d.Sum(digest[:0])
	return
}
func lr115Spans(t *testing.T, phase string, rows, rep, mode int, f func()) {
	t.Helper()
	var a, b runtime.MemStats
	runtime.ReadMemStats(&a)
	now := time.Now()
	f()
	elapsed := time.Since(now)
	runtime.ReadMemStats(&b)
	fmt.Printf("LR115PH %s %d %d %d %d %d\n", phase, rows, rep, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc)
}
func TestLR115SnapshotWriterPhases(t *testing.T) {
	for _, rows := range []int{512, 4096, 16384} {
		t.Run(fmt.Sprint(rows), func(t *testing.T) {
			s, e := OpenStore(t.TempDir())
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			if e = s.CreateBucket("paged"); e != nil {
				t.Fatal(e)
			}
			if e = s.enableSnapshotPages(); e != nil {
				t.Fatal(e)
			}
			if _, e = s.PutObject("paged", "origin", []byte("payload"), "text/plain", nil); e != nil {
				t.Fatal(e)
			}
			for i := range rows - 1 {
				_, _, e = s.CopyObject(CopyObjectRequest{SrcBucket: "paged", SrcKey: "origin", DstBucket: "paged", DstKey: fmt.Sprintf("row-%06d", i)})
				if e != nil {
					t.Fatal(e)
				}
			}
			var desc snapshotDescriptorV1
			desc.SnapshotID = newUUIDv7()
			desc.SourceBucket = "paged"
			desc.SnapshotFormatVersion = snapshotFormatVersion
			desc.CreatedAt = time.Unix(177000, 0).UTC()
			for rep := range 7 {
				runtime.GC()
				lr115Spans(t, "capture", rows, rep, 0, func() {
					desc.Entries, e = s.captureSnapshotEntries("paged", "")
					if e != nil || len(desc.Entries) != rows {
						t.Fatal(e, len(desc.Entries))
					}
				})
				var legacy []byte
				if rep == 0 {
					legacy, e = encodeSnapshotDescriptor(desc)
					if e != nil {
						t.Fatal(e)
					}
					var counts lr115PageCounts
					lr115Spans(t, "coldBuild", rows, rep, 0, func() {
						_, e = s.lr115BuildPages(desc, nil, legacy, sha256.Sum256(legacy), nil, &counts, nil)
						if e != nil {
							t.Fatal(e)
						}
					})
					fmt.Printf("LR115PAGES cold %d %+v\n", rows, counts)
				}
				// Compare the same captured snapshot across modes, rotate order, and then verify byte identity.
				var want []byte
				for step := range 4 {
					mode := (rep + step) % 4
					var payload, portable, got []byte
					var digest [32]byte
					runtime.GC()
					lr115Spans(t, "portable", rows, rep, mode, func() {
						if mode&1 == 0 {
							portable, e = encodeSnapshotDescriptor(desc)
							if e != nil {
								t.Fatal(e)
							}
							digest = sha256.Sum256(portable)
						} else {
							payload, e = json.Marshal(desc)
							if e != nil || len(payload) > maxSnapshotPayload {
								t.Fatal(e, len(payload))
							}
							digest = lr115Digest(payload)
						}
					})
					var c lr115PageCounts
					var scratch *bytes.Buffer
					if mode&2 != 0 {
						scratch = new(bytes.Buffer)
					}
					lr115Spans(t, "warmBuild", rows, rep, mode, func() {
						got, e = s.lr115BuildPages(desc, payload, portable, digest, scratch, &c, nil)
						if e != nil {
							t.Fatal(e)
						}
					})
					if c.hits != c.visits || c.new != 0 {
						t.Fatal("expected warm existing files", c)
					}
					if step == 0 {
						want = got
					} else if !bytes.Equal(want, got) {
						t.Fatal("writer bytes differ", mode)
					}
					if rep == 0 {
						fmt.Printf("LR115PAGES warm %d %d %+v\n", rows, mode, c)
						if _, _, e = s.decodeStoredSnapshot(got, nil); e != nil {
							t.Fatal(e)
						}
					}
				}
			}
		})
	}
}
