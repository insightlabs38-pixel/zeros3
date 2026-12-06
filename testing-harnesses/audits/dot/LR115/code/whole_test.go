package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"
)

func BenchmarkLR115WarmPublication(b *testing.B) {
	for _, rows := range []int{64, 512, 4096, 16384} {
		for _, mode := range []int{0, 1, 2, 3} {
			b.Run(fmt.Sprintf("r%d/m%d", rows, mode), func(b *testing.B) {
				s, e := OpenStore(b.TempDir())
				if e != nil {
					b.Fatal(e)
				}
				defer s.Close()
				if e = s.enableSnapshotPages(); e != nil {
					b.Fatal(e)
				}
				d := lr115ColdDesc(rows)
				if e = s.publishSnapshot(d); e != nil {
					b.Fatal(e)
				}
				want, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
				if e != nil {
					b.Fatal(e)
				}
				b.ReportAllocs()
				for b.Loop() {
					if mode == 0 {
						if e = s.publishSnapshot(d); e != nil {
							b.Fatal(e)
						}
						continue
					}
					var legacy, p []byte
					var digest [32]byte
					if mode&1 == 0 {
						legacy, e = encodeSnapshotDescriptor(d)
						if e != nil {
							b.Fatal(e)
						}
						digest = sha256.Sum256(legacy)
					} else {
						p, e = json.Marshal(d)
						if e != nil || len(p) > maxSnapshotPayload {
							b.Fatal(e, len(p))
						}
						digest = lr115Digest(p)
					}
					var scratch *bytes.Buffer
					if mode&2 != 0 {
						scratch = new(bytes.Buffer)
					}
					var c lr115PageCounts
					frame, e := s.lr115BuildPages(d, p, legacy, digest, scratch, &c, nil)
					if e != nil || c.new != 0 {
						b.Fatal(e, c)
					}
					s.snapshotMu.Lock()
					e = s.publishSnapshotFrame(d.SnapshotID, frame)
					s.snapshotMu.Unlock()
					if e != nil {
						b.Fatal(e)
					}
				}
				got, e := os.ReadFile(s.snapshotPath(d.SnapshotID))
				if e != nil || !bytes.Equal(got, want) {
					b.Fatal("published different bytes", e)
				}
			})
		}
	}
}
