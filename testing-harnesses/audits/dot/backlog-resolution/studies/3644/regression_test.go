package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func spoolDigest3644(t *testing.T, s *repIXRefSpool) ([32]byte, int) {
	t.Helper()
	if e := s.Rewind(); e != nil {
		t.Fatal(e)
	}
	h := sha256.New()
	var row [18]byte
	count := 0
	for {
		r, e := s.Next()
		if e == io.EOF {
			break
		}
		if e != nil {
			t.Fatal(e)
		}
		binary.LittleEndian.PutUint64(row[:], uint64(r.Pos))
		binary.LittleEndian.PutUint64(row[8:], uint64(len(r.Bytes)))
		row[16], row[17] = r.Stream, r.Class
		h.Write(row[:])
		h.Write(r.Bytes)
		count++
	}
	var out [32]byte
	h.Sum(out[:0])
	return out, count
}
func TestBacklogNativePrivateSpool3644(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	source := "/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/resume0216/ma4138/data/newtonsoft.json.dll"
	raw, e := os.ReadFile(source)
	if e != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != "8c1dd5c184b4e2e7ead06971ff3ebcb46783be972292d1deb1061744369b4d80" {
		t.Fatal("actual source", e)
	}
	for _, cap := range []int{1 << 20, 64 << 10, 256} {
		for _, wide := range []bool{false, true} {
			t.Run(fmt.Sprintf("cap%d-wide%v", cap, wide), func(t *testing.T) {
				repIXspoolMem = cap
				var hashes [2][32]byte
				var sizes [2]int64
				for arm := 0; arm < 2; arm++ {
					dir := t.TempDir()
					s, e := repIXNewSortedRefSpool(dir, 10000, 32<<20)
					if e != nil {
						t.Fatal(e)
					}
					s.keyOnly = arm == 1
					dst, e := repIXNewRefSpool(dir, 32<<20)
					if e != nil {
						t.Fatal(e)
					}
					r := rand.New(rand.NewSource(3644))
					var payload int64
					for i := 0; i < 10000; i++ {
						pos, off := int64(r.Intn(333)), int64(r.Intn(200))
						if wide && i%17 == 0 {
							off += 1 << 32
						}
						if wide && i%29 == 0 {
							pos += 1 << 32
						}
						n := r.Intn(21)
						at := r.Intn(len(raw) - n)
						p := raw[at : at+n]
						payload += int64(n)
						if e = s.Append(pos, off, uint8(i%7), uint8(i%11), p); e != nil {
							t.Fatal(e)
						}
					}
					if e = s.CopySorted(dst); e != nil {
						t.Fatal(e)
					}
					if s.f != nil {
						info, e := s.f.Stat()
						if e != nil {
							t.Fatal(e)
						}
						var runBytes int64
						for _, p := range s.runs {
							d, e := os.Stat(p)
							if e != nil {
								t.Fatal(e)
							}
							runBytes += d.Size()
						}
						sizes[arm] = runBytes + payload
						t.Logf("arm%d private run files=%d bytes=%d staged payload file=%d logical written=%d", arm, len(s.runs), runBytes, info.Size(), sizes[arm])
						if arm == 1 && info.Size() != payload {
							t.Fatal("append-only payload size")
						}
					}
					h, n := spoolDigest3644(t, dst)
					if n != 10000 {
						t.Fatal("records", n)
					}
					hashes[arm] = h
					if e = s.Close(); e != nil {
						t.Fatal(e)
					}
					if e = dst.Close(); e != nil {
						t.Fatal(e)
					}
					files, _ := filepath.Glob(filepath.Join(dir, "zeros3-*"))
					if len(files) != 0 {
						t.Fatal("private spool cleanup", files)
					}
				}
				if hashes[0] != hashes[1] {
					t.Fatal("exact sorted payload differs")
				}
				if !wide && sizes[0] > 0 && sizes[1] >= sizes[0] {
					t.Fatal("narrow run did not reduce bytes", sizes)
				}
			})
		}
	}
}
func TestBacklogNativePrivateSpoolFault3644(t *testing.T) {
	old := repIXspoolMem
	defer func() { repIXspoolMem = old }()
	repIXspoolMem = 128
	for _, fault := range []string{"payload", "key"} {
		t.Run(fault, func(t *testing.T) {
			dir := t.TempDir()
			s, e := repIXNewSortedRefSpool(dir, 100, 1<<20)
			if e != nil {
				t.Fatal(e)
			}
			defer s.Close()
			s.keyOnly = true
			for j := 0; j < 8; j++ {
				if e = s.Append(int64(8-j), int64(j), 0, 0, bytes.Repeat([]byte{byte(j)}, 32)); e != nil {
					t.Fatal(e)
				}
			}
			if e = s.flushRun(); e != nil {
				t.Fatal(e)
			}
			if fault == "payload" {
				if e = s.f.Truncate(1); e != nil {
					t.Fatal(e)
				}
			} else {
				p := s.runs[0]
				f, e := os.OpenFile(p, os.O_WRONLY, 0)
				if e != nil {
					t.Fatal(e)
				}
				_, e = f.WriteAt([]byte{0}, 0)
				f.Close()
				if e != nil {
					t.Fatal(e)
				}
			}
			dst, e := repIXNewRefSpool(dir, 1<<20)
			if e != nil {
				t.Fatal(e)
			}
			defer dst.Close()
			if e = s.CopySorted(dst); e == nil {
				t.Fatal("private damage accepted")
			}
		})
	}
}
