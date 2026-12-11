package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"runtime"
	"testing"
)

func ma1311Visit(vs []historyPruneVersion, target int, consume func([]byte) error) error {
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
		b, e := json.Marshal(rb)
		if e != nil {
			return e
		}
		if e := consume(b); e != nil {
			return e
		}
		start = end
	}
	return nil
}

func ma1311HashOne(h hash.Hash, p []byte) {
	var lenWire [8]byte
	binary.LittleEndian.PutUint64(lenWire[:], uint64(len(p)))
	h.Write(lenWire[:])
	h.Write(p)
}
func ma1311Heap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}
func TestMA1311PruneFrameLifetime(t *testing.T) {
	for _, d := range []struct{ ids, target int }{{1024, 48 << 10}, {8192, 48 << 10}, {65536, 48 << 10}, {1024, 120}} {
		t.Run(fmt.Sprintf("%d/%d", d.ids, d.target), func(t *testing.T) {
			records := make([]historyPruneVersion, 0, d.ids)
			for i := range d.ids {
				records = append(records, historyPruneVersion{
					Bucket: "backup-retention", Key: fmt.Sprintf("tenant/%03d/retained-resource-%012d", i/256, i/13),
					VersionID: fmt.Sprintf("%08x-0000-4000-8000-%012x", i+1, i+123),
				})
			}
			original, e := buildPruneFrames(records, d.target)
			mustOK(t, e)
			ref := sha256.New()
			count, bytesWritten := len(original), 0
			for _, frame := range original {
				ma1311HashOne(ref, frame)
				bytesWritten += len(frame)
			}
			expected := ref.Sum(nil)
			original = nil
			for pair := range 5 {
				for slot := range 2 {
					mode := (pair + slot) % 2
					got := sha256.New()
					base := ma1311Heap()
					var held uint64
					entries := 0
					if mode == 0 {
						frames, e := buildPruneFrames(records, d.target)
						mustOK(t, e)
						held = ma1311Heap()
						for _, frame := range frames {
							ma1311HashOne(got, frame)
							entries++
						}
						runtime.KeepAlive(frames)
					} else {
						e := ma1311Visit(records, d.target, func(frame []byte) error {
							if entries == 0 {
								held = ma1311Heap()
							}
							ma1311HashOne(got, frame)
							entries++
							return nil
						})
						mustOK(t, e)
					}
					runtime.KeepAlive(records)
					if entries != count || !bytes.Equal(got.Sum(nil), expected) || held == 0 {
						t.Fatal("exact frame witness differs", d.ids, mode)
					}
					t.Logf("ids=%d target=%d frames=%d bytes=%d pair=%d mode=%d baseline=%d held=%d delta=%d sha=%x",
						d.ids, d.target, entries, bytesWritten, pair, mode, base, held, int64(held)-int64(base), expected)
				}
			}
		})
	}
}
