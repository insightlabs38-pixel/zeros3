package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func ma2Image(n, payload int, valid bool) []byte {
	indexOff := packHeaderSize + n*(packRecordHeaderSize+payload)
	b := make([]byte, indexOff+n*packIndexEntrySize+packFooterSize)
	putPackHeader(b)
	ix := b[indexOff : len(b)-packFooterSize]
	for i := range n {
		hdr := packHeaderSize + i*(packRecordHeaderSize+payload)
		p := b[hdr+packRecordHeaderSize : hdr+packRecordHeaderSize+payload]
		var key [8]byte
		binary.LittleEndian.PutUint64(key[:], uint64(i))
		sum := sha256.Sum256(key[:])
		if valid {
			for j := range p {
				p[j] = key[j%len(key)] ^ byte(j*17)
			}
			sum = sha256.Sum256(p)
		}
		e := packEntry{sha: sum, off: uint64(hdr + packRecordHeaderSize), logical: uint32(payload), stored: uint32(payload), codec: packCodecRaw}
		putPackRecordHeader(b[hdr:], e)
		putPackIndexEntry(ix[i*packIndexEntrySize:], e)
	}
	putPackFooter(b[len(b)-packFooterSize:], uint64(n), uint64(indexOff), sha256.Sum256(b[:len(b)-packFooterSize]), crc32.Checksum(ix, packCRC))
	return b
}

func BenchmarkMA2Index(b *testing.B) {
	for _, n := range []int{1, 1024, 81920} {
		img := ma2Image(n, 1, false)
		path := filepath.Join(b.TempDir(), fmt.Sprintf("%x.pack", sha256.Sum256(img[:len(img)-packFooterSize])))
		if err := os.WriteFile(path, img, 0600); err != nil {
			b.Fatal(err)
		}
		b.Run(fmt.Sprintf("scan/%d", n), func(b *testing.B) {
			br := bufio.NewReaderSize(nil, 256<<10)
			rd := bytes.NewReader(img)
			var touched uint8
			b.ReportAllocs()
			b.SetBytes(int64(n * packIndexEntrySize))
			for b.Loop() {
				_, err := scanPackLayout(rd, int64(len(img)), br, nil, func(_ uint64, e *packEntry) error { touched ^= e.sha[0]; return nil })
				if err != nil {
					b.Fatal(err)
				}
			}
			ma2Touched = touched
		})
		b.Run(fmt.Sprintf("load/%d", n), func(b *testing.B) {
			var w packIndexWorker
			dst := make([]locRec, n)
			if _, _, hi, err := w.load(path, dst, 0, tierHot); err != nil || hi != n {
				b.Fatalf("prime rows=%d err=%v", hi, err)
			}
			b.ReportAllocs()
			b.SetBytes(int64(n * packIndexEntrySize))
			for b.Loop() {
				_, _, hi, err := w.load(path, dst, 0, tierHot)
				if err != nil || hi != n {
					b.Fatalf("rows=%d err=%v", hi, err)
				}
			}
		})
	}
	img := ma2Image(4096, 4096, true)
	fn := filepath.Join(b.TempDir(), "exact.pack")
	if err := os.WriteFile(fn, img, 0600); err != nil {
		b.Fatal(err)
	}
	e, h, err := readPackLayout(bytes.NewReader(img), int64(len(img)))
	if err != nil {
		b.Fatal(err)
	}
	b.Run("verify-exact/4096x4KiB", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(int64(len(img)))
		for b.Loop() {
			if _, err := verifyPackExact(fn, e, h); err != nil {
				b.Fatal(err)
			}
		}
	})
	const n = 32768
	root := b.TempDir()
	s, err := OpenStore(root)
	if err != nil {
		b.Fatal(err)
	}
	img = ma2Image(n, 256, true)
	fn = filepath.Join(root, "tmp", "ma2-open.pack")
	if err := os.WriteFile(fn, img, 0600); err != nil {
		b.Fatal(err)
	}
	e, h, err = readPackLayout(bytes.NewReader(img), int64(len(img)))
	if err != nil {
		b.Fatal(err)
	}
	if _, err := s.publishPackExact(tierHot, fn, e, &h); err != nil {
		b.Fatal(err)
	}
	if err := s.Close(); err != nil {
		b.Fatal(err)
	}
	b.Run("reopen/32768x256B", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			s, err := openStoreWithLocator(root, false, false, false, false, false)
			if err != nil {
				b.Fatal(err)
			}
			ps := s.packSnap()
			if len(ps.packs) != 1 || ps.packs[0].records != n || len(ps.bad) != 0 {
				b.Fatal("pack not completely indexed")
			}
			if err := s.Close(); err != nil {
				b.Fatal(err)
			}
		}
	})
}

var ma2Touched uint8

// Only the index window is shortened: footer and header remain accessible.
type ma2Cut struct {
	b               []byte
	start, cut, end int64
	failure         error
}

func (r ma2Cut) ReadAt(p []byte, off int64) (int, error) {
	if off >= r.start && off < r.end {
		n := copy(p, r.b[min(off, r.cut):r.cut])
		if n < len(p) {
			return n, r.failure
		}
		return n, nil
	}
	return bytes.NewReader(r.b).ReadAt(p, off)
}

func TestMA2ScanDifferential(t *testing.T) {
	const n = 111
	img := ma2Image(n, 1, false)
	off := int64(packHeaderSize + n*(packRecordHeaderSize+1))
	end := int64(len(img) - packFooterSize)
	type outcome struct {
		sum   [32]byte
		count uint64
		calls []packEntry
		err   string
	}
	run := func(fn func(io.ReaderAt, int64, *bufio.Reader, func(uint64), func(uint64, *packEntry) error) ([32]byte, error), r io.ReaderAt, size, buf, visitErr int) outcome {
		var o outcome
		var br *bufio.Reader
		if buf > 0 {
			br = bufio.NewReaderSize(nil, buf)
		}
		sum, err := fn(r, int64(size), br, func(n uint64) { o.count = n }, func(i uint64, e *packEntry) error {
			o.calls = append(o.calls, *e)
			if int(i) == visitErr {
				return errors.New("visit after valid entry")
			}
			return nil
		})
		o.sum = sum
		if err != nil {
			o.err = err.Error()
		}
		return o
	}
	same := func(r io.ReaderAt, size, buf, visit int) {
		t.Helper()
		want := run(ma2OriginalScan, r, size, buf, visit)
		got := run(scanPackLayout, r, size, buf, visit)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("size=%d buf=%d visit=%d: got %q after %d calls; want %q after %d calls", size, buf, visit, got.err, len(got.calls), want.err, len(want.calls))
		}
	}
	for _, buf := range []int{0, 16, 52, 53, 99, 104, 128, 4096} {
		same(bytes.NewReader(img), len(img), buf, -1)
		for _, i := range []int{0, 1, 2, 50, 110} {
			same(bytes.NewReader(img), len(img), buf, i)
		}
		for _, at := range []int64{0, 1, 51, 52, 53, 103, 104, 105, 1023, 4094, end - off - 1} {
			for _, f := range []error{io.EOF, io.ErrUnexpectedEOF, errors.New("media read failed")} {
				r := ma2Cut{img, off, off + at, end, f}
				same(r, len(img), buf, -1)
				same(r, len(img), buf, 0)
			}
		}
		for _, pos := range []int{0, 5, len(img) - 1, int(off), int(off) + 32, int(off) + 40, int(off) + 48, int(off) + 49, int(off) + 2*52 + 50, int(end) - 1} {
			b := bytes.Clone(img)
			b[pos] ^= 0xff
			same(bytes.NewReader(b), len(b), buf, -1)
		}
		for _, n := range []int{0, 1, 1023} {
			b := ma2Image(n, 1, false)
			same(bytes.NewReader(b), len(b), buf, -1)
		}
	}
}
