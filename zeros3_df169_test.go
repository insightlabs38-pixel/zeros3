//go:build linux

package main

import (
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"
)

// df169Run writes a run over recs (sorted by digest, offsets anywhere within
// 1 MiB) and the file whose index it refers to: recs in offset order.
func df169Run(t testing.TB, dir, name string, recs []locRec, stats *locRunStats) (*locRun, string) {
	t.Helper()
	order := make(map[uint64]int, len(recs))
	const size = 4 << 20
	at := int64(size - packFooterSize - len(recs)*packIndexEntrySize)
	index := make([]byte, 0, len(recs)*packIndexEntrySize)
	sorted := append([]locRec(nil), recs...)
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j-1].off() > sorted[j].off(); j-- {
			sorted[j-1], sorted[j] = sorted[j], sorted[j-1]
		}
	}
	for i, r := range sorted {
		order[r.off()] = i
		var b [packIndexEntrySize]byte
		putPackIndexEntry(b[:], packEntry{sha: r.sum, off: r.off(), stored: r.stored, logical: r.logical(), codec: byte(r.lc >> 24)})
		index = append(index, b[:]...)
	}
	pack := filepath.Join(dir, name+".index")
	f, err := os.Create(pack)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(size); err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt(index, at); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	info := packInfo{id: "00000000000000000000000000000000000000000000000000000000000000aa", size: size, records: len(recs)}
	w, err := newLocRunWriter(dir, len(recs), 64)
	if err != nil {
		t.Fatal(err)
	}
	k, err := w.addPack(locRunPack{info: info, rows: len(recs), indexCRC: crc32.Checksum(index, castagnoliTable)})
	if err != nil {
		t.Fatal(err)
	}
	for i := range recs {
		e := order[recs[i].off()]
		if err := w.add(binary.BigEndian.Uint64(recs[i].sum[:8]), k, uint32(e), locRunCheck(index[e*packIndexEntrySize:]), false); err != nil {
			t.Fatal(err)
		}
	}
	run, err := w.finish(dir, name, stats)
	if err != nil {
		t.Fatal(err)
	}
	return run, pack
}
