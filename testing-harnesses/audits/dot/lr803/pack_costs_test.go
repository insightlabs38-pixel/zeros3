package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func lr803Bytes(t *testing.T, path string, inflate bool) []byte {
	t.Helper()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	var r io.Reader = f
	if inflate {
		z, e := gzip.NewReader(f)
		if e != nil {
			t.Fatal(e)
		}
		defer z.Close()
		r = z
	}
	data, e := io.ReadAll(io.LimitReader(r, 256<<20))
	if e != nil || len(data) >= 256<<20 {
		t.Fatal(path, len(data), e)
	}
	return data
}
func TestLR803NativePackRecordCosts(t *testing.T) {
	root := os.Getenv("LR803_ROOT")
	if root == "" {
		t.Skip("audit fixture root required")
	}
	out := filepath.Join(root, "lr803", "tmp")
	s, e := OpenStore(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	writer, e := s.newPackBuilder(tierHot, newPackCompressor(), 96)
	if e != nil {
		t.Fatal(e)
	}
	defer writer.Abort()
	frame := int(s.newPackRecordBytes())
	c := newPackCompressor()
	priced := make(map[[32]byte]uint32)
	var verifiedCosts []uint32
	sampleCounts := [2]int{}
	for _, family := range []string{"libarchive", "curl"} {
		for _, inflate := range []bool{false, true} {
			for ix := 0; ix < 6; ix++ {
				prefix := fmt.Sprintf("%s-%d-%t", family, ix, inflate)
				var path string
				if family == "libarchive" {
					path = filepath.Join(root, "lr803", "fixture", fmt.Sprintf("libarchive-3.8.%d.tar.gz", ix+4))
				} else {
					path = filepath.Join(root, "lr737", "fixture", fmt.Sprintf("curl-8.%d.0.tar.gz", ix+19))
				}
				data := lr803Bytes(t, path, inflate)
				var logical, stored []byte
				var n, total, body int
				var row [36]byte
				emit := func(data []byte) {
					for i := 0; i < len(data); {
						j := i + findCDCBoundary(data[i:])
						if j <= i || j > len(data) {
							t.Fatal("invalid digest slice", prefix, i, j)
						}
						chunk := data[i:j]
						dig := sha256.Sum256(chunk)
						cost, ok := priced[dig]
						if !ok {
							encoded, _ := c.encode(chunk)
							cost = uint32(len(encoded) + frame)
							priced[dig] = cost
						}
						mode := 0
						if int(cost) < len(chunk)+frame {
							mode = 1
						}
						if sampleCounts[mode] < 48 {
							writer.Add(dig, chunk)
							verifiedCosts = append(verifiedCosts, cost)
							sampleCounts[mode]++
						}
						copy(row[:32], dig[:])
						binary.LittleEndian.PutUint32(row[32:], uint32(len(chunk)))
						logical = append(logical, row[:]...)
						binary.LittleEndian.PutUint32(row[32:], cost)
						stored = append(stored, row[:]...)
						total += int(cost)
						n++
						i = j
					}
					body += len(data)
				}
				write := func(mode string) {
					for suffix, data := range map[string][]byte{"logical": logical, "stored": stored} {
						if e = os.WriteFile(filepath.Join(out, mode+"-"+suffix+".refs"), data, 0600); e != nil {
							t.Fatal(e)
						}
					}
				}
				emit(data)
				write(prefix)
				t.Logf("LR803 %s logical=%d framed=%d refs=%d sha256=%x", prefix, len(data), total, n, sha256.Sum256(data))
				if inflate {
					n, total, body = 0, 0, 0
					logical, stored = logical[:0], stored[:0]
					rd := tar.NewReader(bytes.NewReader(data))
					files := 0
					for {
						h, e := rd.Next()
						if e == io.EOF {
							break
						}
						if e != nil {
							t.Fatal(e)
						}
						if h.Typeflag != tar.TypeReg || h.Size <= 0 {
							continue
						}
						if h.Size > 16<<20 {
							t.Fatal("unexpected large entry", h.Name, h.Size)
						}
						chunk, e := io.ReadAll(rd)
						if e != nil || int64(len(chunk)) != h.Size {
							t.Fatal(h.Name, e)
						}
						emit(chunk)
						files++
					}
					if files == 0 {
						t.Fatal("empty tree", path)
					}
					write(fmt.Sprintf("%s-%d-tree", family, ix))
					t.Logf("LR803 %s-%d-tree logical=%d framed=%d refs=%d files=%d", family, ix, body, total, n, files)
				}
			}
		}
	}
	p, _, e := writer.Finish()
	if e != nil {
		t.Fatal(e)
	}
	defer os.Remove(p)
	_, ents, e := verifyPackFile(p)
	if e != nil {
		t.Fatal(e)
	}
	if sampleCounts != [2]int{48, 48} {
		t.Fatal("codec controls absent", sampleCounts)
	}
	if len(ents) != len(verifiedCosts) {
		t.Fatal("record count mismatch", len(ents), len(verifiedCosts))
	}
	st, e := os.Stat(p)
	if e != nil {
		t.Fatal(e)
	}
	n := int64(packHeaderSize + packFooterSize)
	for i, en := range ents {
		if en.stored+uint32(frame) != verifiedCosts[i] {
			t.Fatal("physical record pricing mismatch", i, en.stored, verifiedCosts[i])
		}
		n += int64(verifiedCosts[i])
	}
	if n != st.Size() {
		t.Fatal("framing price mismatch", n, st.Size())
	}
	t.Logf("LR803 physical representative raw=48 coded=48 records=%d size=%d frame=%d fixed=%d", len(ents), n, frame, packHeaderSize+packFooterSize)
}
