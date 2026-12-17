package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"syscall"
	"testing"
	"time"
)

type repairRecord4646 struct {
	data []byte
	sum  [32]byte
}

func TestMA4646Ext4PackAlignment(t *testing.T) {
	mount := os.Getenv("MA4614_FS")
	if mount == "" {
		t.Fatal("need exact ext4 fixture root")
	}
	for _, shape := range []string{"tiny", "mixed"} {
		t.Run(shape, func(t *testing.T) {
			root, e := os.MkdirTemp(mount, "zs-alignment-")
			if e != nil {
				t.Fatal(e)
			}
			defer os.RemoveAll(root)
			must := func(e error) {
				t.Helper()
				if e != nil {
					t.Fatal(e)
				}
			}
			var fs syscall.Statfs_t
			must(syscall.Statfs(root, &fs))
			if fs.Type != 0xEF53 || fs.Bsize != 4096 {
				t.Fatal("expected 4 KiB ext4 fixture", fs.Type, fs.Bsize)
			}
			s, e := OpenStore(root)
			must(e)
			defer s.Close()
			records := make([]repairRecord4646, 1024)
			for i := range records {
				id := fmt.Sprintf("%08x-002a-4fd0-9000-%012x", i+1, i+1)
				h := fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
				refs := 4
				if shape == "mixed" && i%5 == 1 {
					refs = 128
				}
				m := manifestV1{ManifestFormatVersion: manifestFormatVersion, CDCFormatVersion: cdcFormatVersion,
					HashAlgorithm: "sha256", ManifestUUID: id, TotalLength: int64(refs) * 32768, ObjectSHA256: h,
					ContentType: "application/octet-stream", CreatedAt: time.Unix(1, 0).UTC(), Chunks: make([]chunkRef, refs)}
				for j := range m.Chunks {
					m.Chunks[j] = chunkRef{SHA256: h, Length: 32768}
				}
				wire, e := encodeBinaryManifest(m)
				must(e)
				records[i] = repairRecord4646{wire, sha256.Sum256(wire)}
			}
			measure := func(records []repairRecord4646) (int64, int64) {
				t.Helper()
				b, e := s.newPackBuilder(tierHot, nil, len(records))
				must(e)
				defer b.Abort()
				want := make(map[[32]byte][]byte, len(records))
				for _, r := range records {
					want[r.sum] = r.data
					b.addEncoded(r.sum, len(r.data), r.data, packCodecRaw)
				}
				path, list, e := b.Finish()
				must(e)
				defer os.Remove(path)
				f, e := os.Open(path)
				must(e)
				defer f.Close()
				st, e := f.Stat()
				must(e)
				persisted, _, e := readPackLayout(f, st.Size())
				must(e)
				if len(list) != len(persisted) || len(persisted) != len(records) {
					t.Fatal("wrong persisted roster", len(list), len(persisted))
				}
				for _, entry := range persisted {
					expected, ok := want[entry.sha]
					got := make([]byte, entry.stored)
					_, e := f.ReadAt(got, int64(entry.off))
					must(e)
					if !ok || entry.codec != packCodecRaw || !bytes.Equal(expected, got) || sha256.Sum256(got) != entry.sha {
						t.Fatal("record proof or bytes", entry.off)
					}
					delete(want, entry.sha)
				}
				if len(want) > 0 {
					t.Fatal("unverified native records", len(want))
				}
				return st.Size(), allocatedBytes(path)
			}
			for _, plan := range []struct{ width, budget int }{
				{8, 0}, {10, 0}, {11, 0}, {16, 0}, {21, 0}, {32, 0}, {64, 0}, {1024, 0}, {0, 4096}, {0, 16384},
			} {
				var total, blocks int64
				var oversized, files int
				for at := 0; at < len(records); {
					end := at
					if plan.width > 0 {
						end = min(len(records), at+plan.width)
					} else {
						fill := packHeaderSize + packFooterSize
						for end < len(records) {
							next := len(records[end].data) + packRecordHeaderSize + packIndexEntrySize
							if end > at && fill+next > plan.budget {
								break
							}
							fill += next
							end++
							if end == at+1 && fill > plan.budget {
								oversized++
								break
							}
						}
					}
					logical, alloc := measure(records[at:end])
					if plan.budget > 0 && logical > int64(plan.budget) && end != at+1 {
						t.Fatal("over capacity group", plan, at, end, logical)
					}
					if alloc < logical {
						t.Fatal("unexpected reflink/sparse packing", logical, alloc)
					}
					total += logical
					blocks += alloc
					files++
					at = end
				}
				if shape == "tiny" && plan.width == 10 && blocks != 421888 {
					t.Fatal("ten-record allocation cliff moved", blocks)
				}
				if shape == "tiny" && plan.width == 11 && blocks != 765952 {
					t.Fatal("eleven-record allocation cliff moved", blocks)
				}
				t.Logf("MA4646 shape=%s width=%d budget=%d files=%d records=%d logical=%d blocks=%d oversized_single=%d", shape, plan.width, plan.budget, files, len(records), total, blocks, oversized)
			}
		})
	}
}
