package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"slices"
)

var ma1506Enable bool
var ma1506Selections int

func ma1506Worthy(entries []packEntry, size int64) bool {
	var covered int64
	for _, e := range entries {
		if e.codec != packCodecRaw {
			return false
		}
		if e.logical > 1<<remoteRawBlockLog {
			covered += int64(e.stored)
		}
	}
	return covered >= 1<<20 && covered >= size-size/20
}

// Test-only all-raw encoder: one increasing body walk feeds the same
// full-pack SHA-256 and the same per-record/per-block digests. It never
// returns a candidate sidecar until the entire packed body proof matches.
func ma1506CoRead(f io.ReaderAt, size int64, id string, objectOffset int64, entries []packEntry, bodySHA [32]byte) ([]byte, error) {
	var e error
	for _, r := range entries {
		if r.codec != packCodecRaw {
			return nil, fmt.Errorf("all-raw fixture required")
		}
	}
	h := sha256.New()
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1)
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	var data, buf []byte
	cursor, bodyEnd := int64(0), size-packFooterSize
	indexed := 0
	for _, r := range entries {
		off := int64(r.off)
		end := off + int64(r.stored)
		if cursor > off || end > bodyEnd {
			return nil, fmt.Errorf("unexpected pack geometry")
		}
		buf = slices.Grow(buf[:0], int(end-cursor))[:int(end-cursor)]
		if _, e = f.ReadAt(buf, cursor); e != nil {
			return nil, e
		}
		h.Write(buf)
		payload := buf[off-cursor:]
		cursor = end
		if r.logical <= bs {
			continue
		}
		if sha256.Sum256(payload) != r.sha {
			return nil, fmt.Errorf("raw record verification failed")
		}
		grid, count := rawGrid(off, int64(r.logical), align, rawLog)
		start := len(data)
		for k := range count {
			lo, hi := int64(0), grid-off
			if k > 0 {
				lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
			}
			key := sha256.Sum256(payload[lo:min(int64(r.logical), hi)])
			data = append(data, key[:]...)
		}
		head = binary.LittleEndian.AppendUint64(head, r.off)
		head = append(head, remoteReadRaw, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		indexed++
	}
	if _, e = io.Copy(h, io.NewSectionReader(f, cursor, bodyEnd-cursor)); e != nil {
		return nil, e
	}
	got := h.Sum(nil)
	if !bytes.Equal(got, bodySHA[:]) || hex.EncodeToString(got) != id {
		return nil, fmt.Errorf("raw pack proof failed")
	}
	if indexed == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(indexed))
	return append(head, data...), nil
}
