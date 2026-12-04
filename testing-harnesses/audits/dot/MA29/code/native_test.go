package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"testing"
)

// These cases exercise the actual store, root publication and the packed CAS,
// without the HTTP adapter; every good read is checked against original bytes.
func BenchmarkMA29Native(b *testing.B) {
	for _, kind := range []string{"SQLite", "CAR", "Merkle", "TAR"} {
		b.Run(kind, func(b *testing.B) {
			var p []byte
			switch kind {
			case "SQLite":
				p = repTestSQLite(240, 4096, 729)
			case "CAR":
				p = repTestCAR(repTestBlocks(192, 2300, 730))
			case "TAR":
				p = repTestTar(b, map[string][]byte{"db": repTestSQLite(160, 4096, 732), "car": repTestCAR(repTestBlocks(140, 2400, 733)), "small": bytes.Repeat([]byte("tiny"), 1024)}, []string{"db", "car", "small"})
			case "Merkle":
				p = repTestMerkleSnapshot(1, repTestKeys(2400, 731), nil)
			}
			dir := b.TempDir()
			s, e := OpenStore(dir)
			if e != nil {
				b.Fatal(e)
			}
			s.setRepMode(repModePrefer)
			if e = s.CreateBucket("b"); e != nil {
				b.Fatal(e)
			}
			if _, e = s.PutObject("b", "obj", p, "application/octet-stream", nil); e != nil {
				b.Fatal(e)
			}
			s.Close()
			if _, e = compactStore(dir, repSmallCompact()); e != nil {
				b.Fatal(e)
			}
			s, e = OpenStore(dir)
			if e != nil {
				b.Fatal(e)
			}
			defer s.Close()
			s.setRepMode(repModePrefer)
			_, m, e := s.HeadObject("b", "obj")
			if e != nil || !repHasRoot(s, m.ManifestUUID) {
				b.Fatal("native representation not built", e)
			}
			for _, work := range []struct {
				name         string
				r            byteRange
				serial, cold bool
			}{
				{"Warm4KiB", byteRange{32768, 36863}, false, false},
				{"ColdRoot4KiB", byteRange{32768, 36863}, true, true},
				{"WarmWhole", byteRange{0, int64(len(p) - 1)}, false, false},
			} {
				b.Run(work.name, func(b *testing.B) {
					want := p[work.r.start : work.r.end+1]
					verify := func() error {
						if work.cold {
							s.repCache().dropRoot(m.ManifestUUID)
						}
						read, e := s.repOpenReader(m, work.r)
						if e != nil {
							return e
						}
						if read == nil {
							return fmt.Errorf("native reader absent")
						}
						defer read.close()
						at := 0
						for {
							out, e := read.next()
							if e == io.EOF {
								break
							}
							if e != nil {
								return e
							}
							if at+len(out) > len(want) || !bytes.Equal(out, want[at:at+len(out)]) {
								return fmt.Errorf("byte mismatch at %d", at)
							}
							at += len(out)
						}
						if at != len(want) {
							return fmt.Errorf("short native result")
						}
						return nil
					}
					if e := verify(); e != nil {
						b.Fatal(e)
					}
					b.ReportAllocs()
					b.SetBytes(int64(len(want)))
					b.ResetTimer()
					if work.serial {
						for i := 0; i < b.N; i++ {
							if e := verify(); e != nil {
								b.Fatal(e)
							}
						}
					} else {
						b.RunParallel(func(pb *testing.PB) {
							for pb.Next() {
								if e := verify(); e != nil {
									b.Error(e)
									return
								}
							}
						})
					}
					b.StopTimer()
				})
			}
			root, e := s.loadRepRoot(m.ManifestUUID)
			if e != nil {
				b.Fatal(e)
			}
			wire, e := root.marshal()
			if e != nil {
				b.Fatal(e)
			}
			// The random UUID is canonical within a stored fixture; mask it only when
			// logging for cross-fixture comparison. Other exact codec receipts preserve it.
			root.ManifestUUID = "ma29-native-" + kind
			portable, e := root.marshal()
			if e != nil {
				b.Fatal(e)
			}
			b.Logf("%s payload=%x canonical-root-minus-uuid=%x root-bytes=%d descriptors=%d", kind, sha256.Sum256(p), sha256.Sum256(portable), len(wire), len(root.Descs))
		})
	}
}
