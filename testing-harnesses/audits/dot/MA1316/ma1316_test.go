package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"runtime"
	"testing"
	"time"
)

func ma1316ReuseVisit(vs []historyPruneVersion, target int, use func([]byte) error) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	for start := 0; start < len(vs); {
		// Find the same split and count contiguous key groups.
		end, groups, estimate := start, 0, 0
		for end < len(vs) {
			v := vs[end]
			if end == start || vs[end-1].Bucket != v.Bucket || vs[end-1].Key != v.Key {
				estimate += len(v.Bucket) + len(v.Key) + 64
				groups++
			}
			estimate += len(v.VersionID) + 4
			end++
			if estimate >= target {
				break
			}
		}
		rb := journalPruneHistoryPayload{Entries: make([]journalPruneHistoryEntry, 0, groups)}
		// One backing slice for all groups in this frame, used only through Marshal.
		ids := make([]string, end-start)
		groupStart := start
		for i := start; i <= end; i++ {
			if i < end {
				ids[i-start] = vs[i].VersionID
			}
			if i > start && (i == end || vs[i].Bucket != vs[i-1].Bucket || vs[i].Key != vs[i-1].Key) {
				v := vs[groupStart]
				rb.Entries = append(rb.Entries, journalPruneHistoryEntry{
					Bucket: v.Bucket, Key: v.Key, VersionIDs: ids[groupStart-start : i-start : i-start],
				})
				groupStart = i
			}
		}
		buf.Reset()
		if e := enc.Encode(rb); e != nil {
			return e
		}
		span := buf.Bytes()
		// Encoder.Encode writes one newline after JSON; the journal's wire
		// uses just the object. The caller borrows span until use returns.
		if len(span) == 0 || span[len(span)-1] != '\n' {
			return errors.New("test: missing encoder newline")
		}
		if e := use(span[: len(span)-1 : len(span)-1]); e != nil {
			return e
		}
		start = end
	}
	return nil
}

func ma1316Feed(h hash.Hash, f []byte) {
	var n [8]byte
	binary.LittleEndian.PutUint64(n[:], uint64(len(f)))
	h.Write(n[:])
	h.Write(f)
}
func TestMA1316StreamingEncoderReuse(t *testing.T) {
	for _, lane := range []struct {
		name                string
		keys, depth, target int
	}{
		{"small", 256, 4, pruneFrameTargetBytes}, {"wide", 4096, 8, pruneFrameTargetBytes},
		{"deep", 512, 96, pruneFrameTargetBytes}, {"narrow", 256, 4, 120},
	} {
		t.Run(lane.name, func(t *testing.T) {
			vs := make([]historyPruneVersion, 0, lane.keys*lane.depth)
			for i := range lane.keys {
				key := fmt.Sprintf("tenant-%03d/archive/object-%06d", i%9, i)
				if i%9 == 0 {
					key += " λ & <x>"
				}
				for j := range lane.depth {
					id := fmt.Sprintf("%08x-0000-4000-8000-%012x", i+1, j+3)
					vs = append(vs, historyPruneVersion{Bucket: "internal-retention", Key: key, VersionID: id})
				}
			}
			reference, e := buildPruneFrames(vs, lane.target)
			mustOK(t, e)
			want := sha256.New()
			size := 0
			for _, f := range reference {
				ma1316Feed(want, f)
				size += len(f)
			}
			expected, wantN := want.Sum(nil), len(reference)
			n := 0
			e = ma1316ReuseVisit(vs, lane.target, func(f []byte) error {
				if n >= len(reference) || !bytes.Equal(f, reference[n]) {
					return errors.New("preserved JSON frame differs")
				}
				n++
				return nil
			})
			mustOK(t, e)
			if n != wantN {
				t.Fatal("frame count differs", n, wantN)
			}
			reference = nil
			for pair := range 7 {
				for arm := range 2 {
					mode := (pair + arm) % 2
					hasher := sha256.New()
					runtime.GC()
					var a, b runtime.MemStats
					runtime.ReadMemStats(&a)
					start := time.Now()
					for j := range 4 {
						hasher.Reset()
						seen, total := 0, 0
						take := func(f []byte) error { ma1316Feed(hasher, f); seen++; total += len(f); return nil }
						if mode == 0 {
							e = visitPruneFrames(vs, lane.target, take)
						} else {
							e = ma1316ReuseVisit(vs, lane.target, take)
						}
						mustOK(t, e)
						if seen != wantN || total != size || !bytes.Equal(hasher.Sum(nil), expected) {
							t.Fatal("nonretaining witness differs", j, mode)
						}
					}
					elapsed := time.Since(start)
					runtime.ReadMemStats(&b)
					t.Logf("lane=%s ids=%d frames=%d bytes=%d pair=%d mode=%d wall=%d alloc=%d mallocs=%d",
						lane.name, len(vs), wantN, size, pair, mode, elapsed.Nanoseconds(), b.TotalAlloc-a.TotalAlloc, b.Mallocs-a.Mallocs)
				}
			}
		})
	}
}
