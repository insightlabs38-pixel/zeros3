package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"slices"
)

func ma1226StockBuildRemoteReadIndex(f io.ReaderAt, size int64, id string, objectOffset int64) ([]byte, error) {
	entries, bodySHA, err := readPackLayout(f, size)
	if err != nil {
		return nil, err
	}
	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, size-packFooterSize)); err != nil {
		return nil, err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != hex.EncodeToString(bodySHA[:]) || got != id {
		return nil, fmt.Errorf("remote: pack %s does not hash to its id; nothing was published", id)
	}
	rawLog := remoteRawBlockLog
	bs := uint32(1) << rawLog
	align := (-objectOffset) & int64(bs-1) // pack offsets on the object's page grid
	head := []byte(remoteReadIndexMagic)
	head = append(head, remoteReadIndexVersion, rawLog, 0, 0, 0, 0, 0, 0)
	head = binary.LittleEndian.AppendUint32(head, uint32(align))
	// Readers look a dictionary up in the index only by the digest block headers
	// cite; the second copy is reached through the pack itself (DF33: with larger
	// dictionaries, indexing it too doubled their local cost).
	cited := map[[32]byte]bool{}
	for _, e := range entries {
		if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			cited[[32]byte(bh[4:36])] = true
		}
	}
	var data, buf []byte
	count := 0
	for _, e := range entries {
		var kind byte
		start := len(data)
		switch {
		case e.codec == packCodecRaw && e.logical > bs:
			buf = slices.Grow(buf[:0], int(e.logical))[:e.logical]
			if _, err := f.ReadAt(buf, int64(e.off)); err != nil {
				return nil, err
			}
			if sha256.Sum256(buf) != e.sha {
				return nil, fmt.Errorf("remote: pack %s record %x is corrupt", id, e.sha[:6])
			}
			g1, n := rawGrid(int64(e.off), int64(e.logical), align, rawLog)
			for k := range n {
				lo, hi := int64(0), g1-int64(e.off)
				if k > 0 {
					lo, hi = hi+(k-1)<<rawLog, hi+k<<rawLog
				}
				sum := sha256.Sum256(buf[lo:min(int64(e.logical), hi)])
				data = append(data, sum[:]...)
			}
			kind = remoteReadRaw
		case isBlockedCodec(e.codec):
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			n := int(binary.LittleEndian.Uint16(bh[2:4]))
			tbl := make([]byte, packBlockHeader+n*packBlockEntry)
			if len(tbl) > int(e.stored) {
				return nil, fmt.Errorf("remote: pack %s record %x has a truncated block table", id, e.sha[:6])
			}
			if _, err := f.ReadAt(tbl, int64(e.off)); err != nil {
				return nil, err
			}
			if _, err := parsePackBlocksCodec(e.codec, tbl, int(e.stored), e.logical); err != nil {
				return nil, fmt.Errorf("remote: pack %s record %x: %w", id, e.sha[:6], err)
			}
			data = append(data, tbl...)
			kind = remoteReadTable
		case (e.codec == packCodecDict || e.codec == packCodecNativeDict) && cited[e.sha]:
			rec := make([]byte, e.stored)
			if _, err := f.ReadAt(rec, int64(e.off)); err != nil {
				return nil, err
			}
			data = append(data, rec...)
			kind = remoteReadRecord
		default:
			continue
		}
		head = binary.LittleEndian.AppendUint64(head, e.off)
		head = append(head, kind, 0, 0, 0)
		head = binary.LittleEndian.AppendUint32(head, uint32(len(data)-start))
		count++
	}
	if count == 0 {
		return nil, nil
	}
	binary.LittleEndian.PutUint32(head[8:12], uint32(count))
	return append(head, data...), nil
}
