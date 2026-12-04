package main

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
)

func ma2OriginalScan(f io.ReaderAt, size int64, br *bufio.Reader, start func(n uint64), visit func(i uint64, e *packEntry) error) ([32]byte, error) {
	identity, err := readPackIndexIdentity(f, size)
	if err != nil {
		return [32]byte{}, err
	}
	bodySHA, indexCRC := identity.bodySHA, identity.indexCRC
	count, indexOff, indexLen := identity.count, identity.offset, identity.length
	if start != nil {
		start(count)
	}
	sec := io.NewSectionReader(f, int64(indexOff), int64(indexLen))
	if br == nil {
		br = bufio.NewReaderSize(sec, 256<<10)
	} else {
		br.Reset(sec)
	}
	// buf and e escape (the reader and visit see them), so they are made once
	// per pack, not once per entry: an open reads every index entry, and a
	// per-entry allocation would make the open's peak heap several times the
	// locator it builds. visit copies what it keeps.
	buf := make([]byte, packIndexEntrySize)
	e := new(packEntry)
	crc := uint32(0)
	next := uint64(packHeaderSize)
	presetMembers, presetCopies := 0, 0
	var first, last packEntry
	for i := uint64(0); i < count; i++ {
		if _, err := io.ReadFull(br, buf); err != nil {
			return bodySHA, fmt.Errorf("pack: reading index entry %d: %w", i, err)
		}
		crc = crc32.Update(crc, packCRC, buf)
		*e = packEntry{}
		copy(e.sha[:], buf[0:32])
		e.off = binary.LittleEndian.Uint64(buf[32:40])
		e.stored = binary.LittleEndian.Uint32(buf[40:44])
		e.logical = binary.LittleEndian.Uint32(buf[44:48])
		e.codec = buf[48]
		if e.codec == packCodecPreset {
			presetMembers++
		}
		if e.codec == packCodecPresetDict {
			presetCopies++
		}
		if !allZero(buf[49:52]) {
			return bodySHA, fmt.Errorf("pack: index entry %d has nonzero reserved bytes", i)
		}
		if err := checkPackLengths(e.codec, e.stored, e.logical); err != nil {
			return bodySHA, fmt.Errorf("pack: index entry %d: %w", i, err)
		}
		if e.off != next+packRecordHeaderSize {
			return bodySHA, fmt.Errorf("pack: index entry %d payload offset %d is not contiguous", i, e.off)
		}
		next = e.off + uint64(e.stored)
		if next > indexOff {
			return bodySHA, fmt.Errorf("pack: index entry %d payload runs past the record area", i)
		}
		if err := visit(i, e); err != nil {
			return bodySHA, err
		}
		if i == 0 {
			first = *e
		}
		last = *e
	}
	if next != indexOff {
		return bodySHA, errors.New("pack: records do not end at the index")
	}
	if crc != indexCRC {
		return bodySHA, errors.New("pack: index checksum mismatch")
	}
	if presetMembers > 0 || presetCopies > 0 {
		if presetMembers == 0 || presetCopies != 2 || count < 3 ||
			first.codec != packCodecPresetDict || last.codec != packCodecPresetDict ||
			first.logical > packDictMaxBytes || last.logical != first.logical+uint32(len(packDictCopyMagic)) {
			return bodySHA, errors.New("pack: invalid pack-local preset layout")
		}
	}
	return bodySHA, nil
}
