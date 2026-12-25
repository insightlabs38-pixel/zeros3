package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

type git286Version struct {
	raw, meta []byte
	tab       []gitEntry
}
type git286Slice struct {
	group  [32]byte
	off, n int
}

func TestBacklogGit286GroupedSmallStreams(t *testing.T) {
	root := os.Getenv("ZEROS3_BACKLOG_284_ROOT")
	for _, family := range []string{"hiredis", "versioned"} {
		t.Run(family, func(t *testing.T) {
			versions := []git286Version{}
			components := map[[32]byte][]byte{}
			for i := 0; i < 4; i++ {
				raw, e := os.ReadFile(filepath.Join(root, fmt.Sprintf("%s-%d.pack", family, i)))
				if e != nil {
					t.Fatal(e)
				}
				s, e := OpenStore(t.TempDir())
				if e != nil {
					t.Fatal(e)
				}
				defer s.Close()
				s.repEnsure()
				b := s.newRepBuilder(int64(len(raw)), nil, nil)
				defer b.close()
				b.sink.Abort()
				b.src.mem = make(map[[32]byte][]byte)
				b.sink = b.newSink()
				b.depth = 1
				rep, e := b.encodeGit(bytes.NewReader(raw), int64(len(raw)))
				if e != nil {
					t.Fatal(e)
				}
				id, e := b.finishRep(rep)
				if e != nil {
					t.Fatal(e)
				}
				if e = b.flush(); e != nil {
					t.Fatal(e)
				}
				if e = b.proof(id, int64(len(raw)), sha256.Sum256(raw)); e != nil {
					t.Fatal(e)
				}
				c := b.env.call(id, rep, 1, nil, io.Discard)
				meta, tab, e := gitTable(c)
				if e != nil {
					t.Fatal(e)
				}
				for _, q := range tab {
					if _, ok := components[q.sha]; !ok {
						data, e := c.getExact(q.sha, q.size)
						if e != nil || sha256.Sum256(data) != q.sha {
							t.Fatal("exact original component", e)
						}
						components[q.sha] = bytes.Clone(data)
					}
				}
				versions = append(versions, git286Version{raw, meta, tab})
			}
			var rawPrice, rawBytes int64
			for _, b := range components {
				rawPrice += packPriceLen(b) + packRecordBytes
				rawBytes += int64(len(b))
			}
			for _, threshold := range []int{512, 2048} {
				for _, target := range []int{8 << 10, 32 << 10, 64 << 10} {
					// Incremental birth cohorts: once a stream is assigned to a group,
					// later versions retain that exact slice. No repacking of old groups.
					groups := map[[32]byte][]byte{}
					index := map[[32]byte]git286Slice{}
					type pendingRow struct {
						id     [32]byte
						off, n int
					}
					var rows []pendingRow
					var group []byte
					pending := map[[32]byte]bool{}
					flush := func() {
						if len(rows) == 0 {
							return
						}
						h := sha256.Sum256(group)
						groups[h] = bytes.Clone(group)
						for _, r := range rows {
							index[r.id] = git286Slice{h, r.off, r.n}
						}
						rows = nil
						group = nil
						clear(pending)
					}
					for _, v := range versions {
						for _, q := range v.tab {
							data := components[q.sha]
							if len(data) > threshold {
								continue
							}
							if _, ok := index[q.sha]; ok || pending[q.sha] {
								continue
							}
							if len(group) > 0 && len(group)+len(data) > target {
								flush()
							}
							rows = append(rows, pendingRow{q.sha, len(group), len(data)})
							pending[q.sha] = true
							group = append(group, data...)
						}
						flush() // a sealed version is a stable ownership boundary
					}
					var altPrice, altRaw int64
					for id, b := range components {
						if _, ok := index[id]; !ok {
							altPrice += packPriceLen(b) + packRecordBytes
							altRaw += int64(len(b))
						}
					}
					for _, b := range groups {
						altPrice += packPriceLen(b) + packRecordBytes
						altRaw += int64(len(b))
					}
					// Charge a complete explicit descriptor directory including original
					// stream identity, group identity and exact offset/length for every slice.
					ids := make([][32]byte, 0, len(index))
					for h := range index {
						ids = append(ids, h)
					}
					slices.SortFunc(ids, func(a, b [32]byte) int { return bytes.Compare(a[:], b[:]) })
					dir := binary.AppendUvarint(nil, uint64(len(ids)))
					for _, h := range ids {
						r := index[h]
						dir = append(dir, h[:]...)
						dir = append(dir, r.group[:]...)
						dir = binary.AppendUvarint(dir, uint64(r.off))
						dir = binary.AppendUvarint(dir, uint64(r.n))
					}
					altPrice += packPriceLen(dir) + packRecordBytes
					altRaw += int64(len(dir))
					for i, v := range versions {
						var out bytes.Buffer
						checked := map[[32]byte]bool{}
						e := repGitRebuildSeq(v.meta, v.tab, func(h [32]byte) ([]byte, error) {
							if r, ok := index[h]; ok {
								g := groups[r.group]
								if !checked[r.group] {
									if sha256.Sum256(g) != r.group {
										return nil, fmt.Errorf("group proof")
									}
									checked[r.group] = true
								}
								b := g[r.off : r.off+r.n]
								if sha256.Sum256(b) != h {
									return nil, fmt.Errorf("stream proof")
								}
								return b, nil
							}
							b := components[h]
							if sha256.Sum256(b) != h {
								return nil, fmt.Errorf("raw stream proof")
							}
							return b, nil
						}, &out)
						if e != nil || !bytes.Equal(out.Bytes(), v.raw) {
							t.Fatal("exact complete grouped native pack", i, e)
						}
					}
					t.Logf("family=%s threshold=%d target=%d original_components=%d grouped_members=%d groups=%d directory_bytes=%d original_logical=%d new_logical=%d original_estimate=%d new_estimate=%d", family, threshold, target, len(components), len(index), len(groups), len(dir), rawBytes, altRaw, rawPrice, altPrice)
				}
			}
		})
	}
}
