package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func lr40Must(t testing.TB, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func lr40Fake(text string, n int) lr40Frame {
	k := sha256.Sum256([]byte(text))
	b := append([]byte("ZPC1D"), k[:]...)
	b = binary.LittleEndian.AppendUint32(b, uint32(n))
	b = append(b, bytes.Repeat([]byte{7}, n)...)
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, lr40CRC))
	return lr40Frame{k, 'D', b}
}
func lr40Events(t testing.TB, root, phase, op string) []lr40Key {
	f, e := os.Open(filepath.Join(root, "trace.tsv"))
	lr40Must(t, e)
	defer f.Close()
	s := bufio.NewScanner(f)
	if !s.Scan() {
		t.Fatal("empty trace")
	}
	var out []lr40Key
	for s.Scan() {
		x := strings.Split(s.Text(), "\t")
		if len(x) != 5 {
			t.Fatal("invalid trace row", s.Text())
		}
		if x[0] == phase && x[1] == op {
			k, e := lr40KeyFrom(x[3])
			lr40Must(t, e)
			out = append(out, k)
		}
	}
	lr40Must(t, s.Err())
	return out
}
func lr40Order(t testing.TB, root, method string) []lr40Frame {
	frames, e := lr40ReadFrames(filepath.Join(root, "frames"))
	lr40Must(t, e)
	if method == "key" {
		return frames
	}
	ksz := lr40Events(t, root, "cold", "write")
	ord := map[lr40Key]int{}
	for i, k := range ksz {
		ord[k] = i
	}
	for _, x := range frames {
		if _, ok := ord[x.key]; !ok {
			t.Fatal("belongs to no native insertion order")
		}
	}
	slices.SortFunc(frames, func(a, b lr40Frame) int {
		if method == "kind" && a.kind != b.kind {
			return int(a.kind) - int(b.kind)
		}
		return ord[a.key] - ord[b.key]
	})
	return frames
}
func TestLR40PackGuard(t *testing.T) {
	all := []lr40Frame{lr40Fake("zero", 0), lr40Fake("small", 253), lr40Fake("big", 5194), lr40Fake("other", 1667)}
	root := filepath.Join(t.TempDir(), "pack")
	lr40Must(t, lr40Build(root, all, 4096))
	for _, mode := range []struct{ hash, keep bool }{{false, false}, {false, true}, {true, true}} {
		l, e := lr40Open(root, mode.hash, mode.keep)
		lr40Must(t, e)
		for _, x := range all {
			got, e := l.get(x.key)
			lr40Must(t, e)
			if !bytes.Equal(got, x.body) {
				t.Fatal("lookup returned different frame", mode)
			}
		}
		if _, e := l.get(sha256.Sum256([]byte("not-in-pack"))); !os.IsNotExist(e) {
			t.Fatal("absent key did not miss", e)
		}
		l.close()
	}
	dup := filepath.Join(t.TempDir(), "duplicate")
	if e := lr40Build(dup, []lr40Frame{all[0], all[0]}, 4096); e == nil {
		t.Fatal("allowed duplicate input")
	}
	entries, e := os.ReadDir(root)
	lr40Must(t, e)
	path := filepath.Join(root, entries[0].Name())
	original, e := os.ReadFile(path)
	lr40Must(t, e)
	for _, pos := range []int{0, 8, 16, 28, len(original) - 1} {
		corrupt := slices.Clone(original)
		corrupt[pos] ^= 1
		lr40Must(t, os.WriteFile(path, corrupt, 0600))
		if l, e := lr40Open(root, false, false); e == nil {
			l.close()
			t.Fatal("opened invalid index", pos)
		}
	}
	lr40Must(t, os.WriteFile(path, original, 0600))
	s, e := lr40Open(root, false, false)
	lr40Must(t, e)
	loc, ok := s.span(all[0].key)
	if !ok {
		t.Fatal("missing known key")
	}
	s.close()
	f, e := os.OpenFile(path, os.O_RDWR, 0600)
	lr40Must(t, e)
	_, e = f.WriteAt([]byte{0x31}, int64(loc.off)+4)
	lr40Must(t, e)
	lr40Must(t, f.Close())
	s, e = lr40Open(root, false, true)
	lr40Must(t, e)
	defer s.close()
	if _, e = s.get(all[0].key); e == nil {
		t.Fatal("altered local frame did not fail checksum")
	}
}
func TestLR40NativeGeometry(t *testing.T) {
	base := os.Getenv("LR40_CAPTURE")
	if base == "" {
		t.Skip("run native capture first")
	}
	groups := []string{"df32", "text-wide", "ladder-wide", "group-true"}
	for _, f := range groups {
		t.Run(f, func(t *testing.T) {
			root := filepath.Join(base, f)
			lf, e := lr40Usage(filepath.Join(root, "frames"))
			lr40Must(t, e)
			t.Logf("LR40LOOSE family=%s entries=%d alloc=%d logical=%d", f, lf.files, lf.allocated, lf.logical)
			for _, method := range []string{"native", "kind", "key"} {
				list := lr40Order(t, root, method)
				for _, n := range []int{16 << 10, 64 << 10, 256 << 10, 1 << 20} {
					dest := filepath.Join(t.TempDir(), "packed")
					lr40Must(t, lr40Build(dest, list, n))
					footprint, e := lr40Usage(dest)
					lr40Must(t, e)
					s, e := lr40Open(dest, false, true)
					lr40Must(t, e)
					if len(s.index) != len(list) {
						t.Fatal("number of keys changed")
					}
					set := sha256.New()
					for _, x := range list {
						got, e := s.get(x.key)
						lr40Must(t, e)
						if !bytes.Equal(x.body, got) {
							t.Fatal("different native entry")
						}
						set.Write(x.key[:])
						set.Write(got)
					}
					s.close()
					t.Logf("LR40PACK family=%s method=%s target=%d files=%d alloc=%d logical=%d frames=%d exact=%x", f, method, n, footprint.files, footprint.allocated, footprint.logical, len(list), set.Sum(nil))
				}
			}
		})
	}
}

type lr40Get func(lr40Key) ([]byte, error)

func lr40BenchSame(b *testing.B, key []lr40Key, get lr40Get) {
	var bytesSum int64
	b.ReportAllocs()
	for b.Loop() {
		for _, k := range key {
			block, err := get(k)
			if err != nil {
				b.Fatal(err)
			}
			bytesSum += int64(len(block))
		}
	}
	n := float64(b.N) * float64(len(key))
	b.ReportMetric(float64(len(key)), "keys/op")
	b.ReportMetric(float64(bytesSum)/n, "frame_B/key")
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/n, "ns/key")
}

func BenchmarkLR40ExactLookups(b *testing.B) {
	base := os.Getenv("LR40_CAPTURE")
	if base == "" {
		b.Skip("native frames required")
	}
	focus := os.Getenv("LR40_BENCH_FAMILY")
	only := os.Getenv("LR40_BENCH_MODE")
	for _, f := range []string{"df32", "text-wide", "ladder-wide", "group-true"} {
		if focus != "" && f != focus {
			continue
		}
		root := filepath.Join(base, f)
		list := lr40Order(b, root, "native")
		hit := lr40Events(b, root, "warm", "hit")
		if len(hit) == 0 {
			b.Fatal("no real warm hits")
		}
		dirs := filepath.Join(b.TempDir(), "packs")
		lr40Must(b, lr40Build(dirs, list, 256<<10))
		for _, m := range []string{"loose", "pack-open", "pack-sorted", "pack-hash"} {
			if only != "" && m != only {
				continue
			}
			b.Run(f+"/"+m, func(b *testing.B) {
				if m == "loose" {
					dir := filepath.Join(root, "frames")
					lr40BenchSame(b, hit, func(k lr40Key) ([]byte, error) { return lr40Loose(dir, k) })
					return
				}
				s, e := lr40Open(dirs, m == "pack-hash", m != "pack-open")
				lr40Must(b, e)
				defer s.close()
				lr40BenchSame(b, hit, s.get)
			})
		}
	}
}
func BenchmarkLR40Reopen(b *testing.B) {
	base := os.Getenv("LR40_CAPTURE")
	if base == "" {
		b.Skip("native frames required")
	}
	for _, f := range []string{"df32", "ladder-wide"} {
		root := filepath.Join(base, f)
		list := lr40Order(b, root, "native")
		for _, n := range []int{64 << 10, 256 << 10, 1 << 20} {
			b.Run(f+"/"+strconv.Itoa(n), func(b *testing.B) {
				target := filepath.Join(b.TempDir(), "pack")
				lr40Must(b, lr40Build(target, list, n))
				b.ReportAllocs()
				for b.Loop() {
					s, e := lr40Open(target, false, true)
					lr40Must(b, e)
					s.close()
				}
			})
		}
	}
}
