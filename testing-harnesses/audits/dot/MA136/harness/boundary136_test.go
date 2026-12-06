package main

import (
	"bytes"
	"crypto/sha256"
	"hash/crc32"
	"os"
	"testing"
)

func TestMA136HeaderBoundary(t *testing.T) {
	for _, left := range []int{1, 7, packRecordHeaderSize - 1, packRecordHeaderSize, packRecordHeaderSize + 1, 80} {
		f, e := os.CreateTemp(t.TempDir(), "boundary*")
		if e != nil {
			t.Fatal(e)
		}
		w := newPackWriter(f)
		kept := &packBuilder{f: f, path: f.Name(), w: w, off: packHeaderSize}
		header := make([]byte, packHeaderSize)
		putPackHeader(header)
		w.Write(header)
		body := bytes.Clone(header)
		entries := []packEntry{}
		a := bytes.Repeat([]byte{37}, packWriteBufBytes-left-packHeaderSize-packRecordHeaderSize)
		for _, raw := range [][]byte{a, bytes.Repeat([]byte{79}, 64)} {
			dig := sha256.Sum256(raw)
			row := packEntry{sha: dig, off: uint64(len(body) + packRecordHeaderSize), logical: uint32(len(raw)), stored: uint32(len(raw)), codec: packCodecRaw}
			entries = append(entries, row)
			rh := make([]byte, packRecordHeaderSize)
			putPackRecordHeader(rh, row)
			body = append(body, rh...)
			body = append(body, raw...)
			kept.addEncoded(dig, len(raw), raw, packCodecRaw)
		}
		off := uint64(len(body))
		ix := make([]byte, packIndexEntrySize*len(entries))
		for i, e := range entries {
			putPackIndexEntry(ix[i*packIndexEntrySize:], e)
		}
		body = append(body, ix...)
		sum := sha256.Sum256(body)
		foot := make([]byte, packFooterSize)
		putPackFooter(foot, uint64(len(entries)), off, sum, crc32.Checksum(ix, packCRC))
		expected := append(body, foot...)
		out, _, err := kept.Finish()
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(out)
		if err != nil || !bytes.Equal(got, expected) {
			t.Fatal("wire difference at pending bytes", left, err)
		}
	}
}

func TestMA136ClosedFileError(t *testing.T) {
	for _, n := range []int{48, 1 << 20} {
		f, err := os.CreateTemp(t.TempDir(), "closed*")
		if err != nil {
			t.Fatal(err)
		}
		w := newPackWriter(f)
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		w.Write(bytes.Repeat([]byte{18}, n))
		if err := w.Flush(); err == nil {
			t.Fatal("lost file error", n)
		}
		w.close()
		w.close()
	}
}
