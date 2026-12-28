package main

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"runtime"
	"testing"
	"time"
)

func stripCRC2650(raw, dst []byte) ([]byte, error) {
	dst = dst[:0]
	for len(raw) > 0 {
		if len(raw) < journalHeaderSize+4 {
			return nil, io.ErrUnexpectedEOF
		}
		n := journalHeaderSize + int(binary.BigEndian.Uint32(raw[16:20]))
		if n < journalHeaderSize || n > len(raw)-4 {
			return nil, io.ErrUnexpectedEOF
		}
		if crc32.Checksum(raw[:n], castagnoliTable) != binary.BigEndian.Uint32(raw[n:n+4]) {
			return nil, fmt.Errorf("original CRC")
		}
		dst = append(dst, raw[:n]...)
		raw = raw[n+4:]
	}
	return dst, nil
}
func expandCRC2650(buf []byte, n int, starts []uint32) ([]byte, []uint32, error) {
	starts = starts[:0]
	if n <= 0 || n > len(buf) {
		return nil, starts, fmt.Errorf("compact length")
	}
	var seq uint64
	for at := 0; at < n; {
		if n-at < journalHeaderSize {
			return nil, starts, io.ErrUnexpectedEOF
		}
		h := buf[at : at+journalHeaderSize]
		if string(h[:4]) != journalMagic || binary.BigEndian.Uint16(h[4:6]) != journalFrameVersion || !journalKnownType(h[6]) {
			return nil, starts, fmt.Errorf("frame header")
		}
		next := binary.BigEndian.Uint64(h[8:16])
		if len(starts) > 0 && next != seq+1 {
			return nil, starts, fmt.Errorf("frame sequence")
		}
		seq = next
		plen := int(binary.BigEndian.Uint32(h[16:20]))
		if plen > maxJournalPayload || plen > n-at-journalHeaderSize {
			return nil, starts, io.ErrUnexpectedEOF
		}
		starts = append(starts, uint32(at))
		at += journalHeaderSize + plen
	}
	if len(buf)-n != 4*len(starts) {
		return nil, starts, fmt.Errorf("logical length")
	}
	from, to := n, len(buf)
	for i := len(starts) - 1; i >= 0; i-- {
		start := int(starts[i])
		size := from - start
		to -= size + 4
		copy(buf[to:to+size], buf[start:from])
		binary.BigEndian.PutUint32(buf[to+size:to+size+4], crc32.Checksum(buf[to:to+size], castagnoliTable))
		from = start
	}
	return buf, starts, nil
}
func TestBacklogCRCOnlyMixed2650(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	raw, e := os.ReadFile("/tmp/zs-base235/zeros3.go")
	must(e)
	dir := t.TempDir()
	s, e := OpenStore(dir)
	must(e)
	must(s.CreateBucket("fixture"))
	must(s.KeepVersions("fixture"))
	tree, e := s.FileTreeCreate()
	must(e)
	vol, e := s.VolumeCreate(1<<20, VolumeGeometry{Block: 4096, Fanout: 64})
	must(e)
	for i := 0; i < 128; i++ {
		var changes []TransactionChange
		for j := 0; j < 8; j++ {
			a := ((i*8 + j) * 131) % 1000000
			changes = append(changes, TransactionChange{Put: fmt.Sprintf("s3://fixture/obj-%04d", i%64*8+j), Base64: bytes.Clone(raw[a : a+4096])})
		}
		if i%8 == 0 {
			tr, e := s.FileTreeRootAt(tree.Tree, 0)
			must(e)
			vr, e := s.VolumeRootAt(vol.Volume, 0)
			must(e)
			req := TransactionRequest{Version: 2, Do: changes, Roots: []TransactionRoot{{Tree: tree.Tree, Expect: tr.Gen, Commitment: fmt.Sprintf("%x", tr.Commitment()), Do: []FileTreeOp{{Op: "put", Path: "/state", Data: raw[i*4096 : i*4096+4096]}}}, {Volume: vol.Volume, Expect: vr.Gen, Commitment: fmt.Sprintf("%x", vr.commit), Write: []TransactionWrite{{Offset: 0, Ranges: []RootRange{{Data: raw[i*4096 : i*4096+4096]}}}}}}}
			_, e = s.Transact(t.Context(), req)
			must(e)
		} else {
			_, e = s.Transact(t.Context(), TransactionRequest{Version: 1, Do: changes})
			must(e)
		}
	}
	for i := 0; i < 512; i++ {
		a := i * 131
		_, e = s.PutObject("fixture", fmt.Sprintf("ordinary-%04d", i), raw[a:a+4096], "", nil)
		must(e)
		if i%3 == 0 {
			must(s.DeleteObject("fixture", fmt.Sprintf("ordinary-%04d", i)))
		}
	}
	_, e = s.createSnapshot(snapshotDescriptorV1{SnapshotFormatVersion: snapshotFormatVersion, SnapshotID: newUUIDv7(), CreatedAt: time.Now().UTC(), SourceBucket: "fixture"}, s.publishSnapshotData)
	must(e)
	end, seq := s.journalEnd()
	data := make([]byte, end)
	_, e = s.journal.log.ReadAt(data, 0)
	must(e)
	var blocks [][]byte
	var size int
	var kinds = map[byte]int{}
	frames := 0
	for remaining := data; len(remaining) > 0; {
		if len(remaining) < journalHeaderSize+4 {
			t.Fatal("partial native")
		}
		n := journalHeaderSize + int(binary.BigEndian.Uint32(remaining[16:20])) + 4
		if n > len(remaining) {
			t.Fatal("partial payload")
		}
		f := remaining[:n]
		remaining = remaining[n:]
		kinds[f[6]]++
		frames++
		if size > 0 && size+n > sealBlockTarget {
			size = 0
		}
		if size == 0 {
			blocks = append(blocks, nil)
		}
		size += n
		blocks[len(blocks)-1] = append(blocks[len(blocks)-1], f...)
	}
	t.Logf("actual mixed native frames=%d seq=%d kinds=%v logical=%d blocks=%d", frames, seq, kinds, end, len(blocks))
	var z bytes.Buffer
	writer, e := flate.NewWriter(&z, sealFlateLevel)
	must(e)
	scratch := make([]byte, 0, sealMaxBlock)
	out := make([]byte, 0, sealMaxBlock)
	var starts []uint32
	for rep := 0; rep < 5; rep++ {
		var sizes [2]int
		var et, dt [2]time.Duration
		var ea, da [2]uint64
		for _, block := range blocks {
			for o := 0; o < 2; o++ {
				arm := (o + rep) % 2
				var a, b runtime.MemStats
				runtime.ReadMemStats(&a)
				at := time.Now()
				in := block
				if arm == 1 {
					scratch, e = stripCRC2650(block, scratch)
					must(e)
					in = scratch
				}
				z.Reset()
				writer.Reset(&z)
				_, e = writer.Write(in)
				must(e)
				must(writer.Close())
				et[arm] += time.Since(at)
				runtime.ReadMemStats(&b)
				ea[arm] += b.TotalAlloc - a.TotalAlloc
				sizes[arm] += z.Len()
				runtime.ReadMemStats(&a)
				at = time.Now()
				entry := sealIndexEntry{logLen: int64(len(block)), crc: crc32.Checksum(block, castagnoliTable)}
				if arm == 0 {
					out, e = inflateSealBlockInto(out, z.Bytes(), entry, "fixture")
					must(e)
				} else {
					out = out[:len(block)]
					got, e := inflateInto(out, z.Bytes(), nil, len(block))
					must(e)
					out, starts, e = expandCRC2650(out, len(got), starts)
					must(e)
					if crc32.Checksum(out, castagnoliTable) != entry.crc {
						t.Fatal("original block CRC")
					}
				}
				dt[arm] += time.Since(at)
				runtime.ReadMemStats(&b)
				da[arm] += b.TotalAlloc - a.TotalAlloc
				if !bytes.Equal(out, block) {
					t.Fatal("exact native original")
				}
			}
		}
		t.Logf("rep=%d stock/compact compressed=%v encode=%v decode=%v encoding allocations=%v decoding allocations=%v offset capacity=%d", rep, sizes, et, dt, ea, da, cap(starts))
	}
	must(s.Close())
	s, e = OpenStore(dir)
	must(e)
	defer s.Close()
	verify, e := s.Verify(true)
	must(e)
	if !verify.OK() {
		t.Fatal(verify.Issues)
	}
}
