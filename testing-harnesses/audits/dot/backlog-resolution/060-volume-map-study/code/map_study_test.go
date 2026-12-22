package mapstudy

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"runtime"
	"slices"
	"testing"
	"time"
)

// Row layout and canonical table encoding match Duet F46's ZVT1 page tables.
// This is a metadata-cost lab, not a volume engine or an adoption proposal.
type volPage struct {
	Index    uint64
	UUID     string
	SHA, Sum [32]byte
	Len      int64
}

func volAppendString(b []byte, s string) []byte {
	b = binary.AppendUvarint(b, uint64(len(s)))
	return append(b, s...)
}
func appendVolTable(b []byte, rows []volPage) []byte {
	b = append(b, 'Z', 'V', 'T', '1')
	b = binary.AppendUvarint(b, uint64(len(rows)))
	for i, p := range rows {
		d := p.Index
		if i > 0 {
			d = p.Index - rows[i-1].Index - 1
		}
		b = binary.AppendUvarint(b, d)
		b = volAppendString(b, p.UUID)
		b = append(b, p.SHA[:]...)
		b = append(b, p.Sum[:]...)
		b = binary.AppendUvarint(b, uint64(p.Len))
	}
	return b
}

const rowsPerTable = 1024

type tableRef struct {
	index  uint64
	digest [32]byte
	length uint64
}

// Original metadata work hashes each table and the concatenated exact map.
func eager(rows []volPage) ([32]byte, []tableRef, int64) {
	h := sha256.New()
	var refs []tableRef
	var n int64
	for i := 0; i < len(rows); {
		table := rows[i].Index / rowsPerTable
		j := i
		for j < len(rows) && rows[j].Index/rowsPerTable == table {
			j++
		}
		b := appendVolTable(nil, rows[i:j])
		h.Write(b)
		refs = append(refs, tableRef{table, sha256.Sum256(b), uint64(len(b))})
		n += int64(len(b))
		i = j
	}
	return [32]byte(h.Sum(nil)), refs, n
}

// Typed root directory commitment is explicitly not the concatenated map hash.
func directory(refs []tableRef) ([32]byte, int64) {
	b := append([]byte{}, 'Z', 'V', 'D', '1')
	b = binary.AppendUvarint(b, uint64(len(refs)))
	for _, r := range refs {
		b = binary.AppendUvarint(b, r.index)
		b = append(b, r.digest[:]...)
		b = binary.AppendUvarint(b, r.length)
	}
	return sha256.Sum256(b), int64(len(b))
}

func dirty(rows []volPage, old []tableRef, index int) ([32]byte, []tableRef, int64) {
	refs := slices.Clone(old)
	t := rows[index].Index / rowsPerTable
	i, _ := slices.BinarySearchFunc(refs, t, func(r tableRef, k uint64) int {
		if r.index < k {
			return -1
		}
		if r.index > k {
			return 1
		}
		return 0
	})
	lo := index
	for lo > 0 && rows[lo-1].Index/rowsPerTable == t {
		lo--
	}
	hi := index + 1
	for hi < len(rows) && rows[hi].Index/rowsPerTable == t {
		hi++
	}
	b := appendVolTable(nil, rows[lo:hi])
	refs[i] = tableRef{t, sha256.Sum256(b), uint64(len(b))}
	root, n := directory(refs)
	return root, refs, n + int64(len(b))
}

func TestF46MapMetadataStudy(t *testing.T) {
	for _, gib := range []int{4, 16, 64, 256} {
		t.Run(fmt.Sprintf("%dGiB", gib), func(t *testing.T) {
			rows := make([]volPage, gib*1024) // Native 1MiB pages.
			for i := range rows {
				var x [8]byte
				binary.LittleEndian.PutUint64(x[:], uint64(i))
				h := sha256.Sum256(x[:])
				rows[i] = volPage{uint64(i), fmt.Sprintf("018f4d2e-6b1a-7c3d-9e2f-%012x", i), h, sha256.Sum256(h[:]), 1 << 20}
			}
			_, refs, _ := eager(rows)
			for trial := 0; trial < 12; trial++ {
				idx := (trial*1973 + 511) % len(rows)
				oldRoot, _ := directory(refs)
				oldRef := refs[idx/rowsPerTable]
				rows[idx].Sum = sha256.Sum256(rows[idx].Sum[:])
				var e, d time.Duration
				var n, m int64
				var newRef, full []tableRef
				var dr [32]byte
				runE := func() { at := time.Now(); _, full, n = eager(rows); e = time.Since(at) }
				runD := func() { at := time.Now(); dr, newRef, m = dirty(rows, refs, idx); d = time.Since(at) }
				runtime.GC()
				if trial%2 == 0 {
					runE()
					runD()
				} else {
					runD()
					runE()
				}
				want, _ := directory(full)
				if dr != want || !slices.Equal(newRef, full) {
					t.Fatal("directory does not match complete rebuild")
				}
				if r, _ := directory(refs); r != oldRoot || refs[idx/rowsPerTable] != oldRef {
					t.Fatal("old directory was modified")
				}
				refs = newRef
				t.Logf("trial=%d pages=%d tables=%d eager=%s dirty=%s bytes=%d/%d", trial, len(rows), len(refs), e, d, n, m)
			}
		})
	}
}
