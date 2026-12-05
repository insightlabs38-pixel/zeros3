package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
)

const (
	lr40PackMagic = "ZL40CK01"
	lr40Head      = 32
	lr40RowSize   = 40
	lr40MaxFile   = 64 << 20
	lr40MaxPacks  = 512
)

var lr40CRC = crc32.MakeTable(crc32.Castagnoli)
var lr40Invalid = errors.New("invalid disposable cache pack or frame")
var lr40Missing = os.ErrNotExist

type lr40Key = [32]byte
type lr40Frame struct {
	key  lr40Key
	kind byte
	body []byte
}
type lr40Span struct{ pack, off, n uint32 }
type lr40Range struct {
	key lr40Key
	at  lr40Span
}
type lr40Foot struct {
	files                       int
	logical, allocated, charged int64
}
type lr40Lookup struct {
	root     string
	dirFiles []string
	fd       []*os.File
	index    []lr40Range
	lookup   map[lr40Key]lr40Span
}

func lr40CheckFrame(b []byte, k lr40Key) bool {
	if len(b) < 45 || len(b) > lr40MaxFile || string(b[:4]) != "ZPC1" || lr40Key(b[5:37]) != k {
		return false
	}
	return uint64(binary.LittleEndian.Uint32(b[37:41])) == uint64(len(b)-45) &&
		crc32.Checksum(b[:len(b)-4], lr40CRC) == binary.LittleEndian.Uint32(b[len(b)-4:])
}
func lr40KeyFrom(s string) (k lr40Key, err error) {
	if len(s) != 64 {
		return k, lr40Invalid
	}
	_, err = hex.Decode(k[:], []byte(s))
	return
}
func lr40Compare(a, b lr40Key) int { return bytes.Compare(a[:], b[:]) }
func lr40Less(a, b lr40Range) int  { return lr40Compare(a.key, b.key) }
func lr40ReadFrames(root string) (out []lr40Frame, err error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, de := range entries {
		if !de.Type().IsRegular() || len(de.Name()) != 64 {
			return nil, lr40Invalid
		}
		key, err := lr40KeyFrom(de.Name())
		if err != nil {
			return nil, err
		}
		b, err := os.ReadFile(filepath.Join(root, de.Name()))
		if err != nil {
			return nil, err
		}
		if !lr40CheckFrame(b, key) {
			return nil, lr40Invalid
		}
		out = append(out, lr40Frame{key, b[4], b})
	}
	return out, nil
}
func lr40Build(root string, list []lr40Frame, target int) error {
	if target < 4096 || target > lr40MaxFile {
		return lr40Invalid
	}
	if _, err := os.Lstat(root); !errors.Is(err, os.ErrNotExist) {
		return lr40Invalid
	}
	d, err := os.MkdirTemp(filepath.Dir(root), ".lr40-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(d)
	seen := map[lr40Key]bool{}
	at := 0
	for k := 0; at < len(list); k++ {
		if k == lr40MaxPacks {
			return lr40Invalid
		}
		cost, j := lr40Head, at
		for j < len(list) {
			x := list[j]
			n := len(x.body) + lr40RowSize
			if n > lr40MaxFile-lr40Head {
				return lr40Invalid
			}
			if j > at && cost+n > target {
				break
			}
			if seen[x.key] || !lr40CheckFrame(x.body, x.key) || x.body[4] != x.kind {
				return lr40Invalid
			}
			seen[x.key] = true
			cost += n
			j++
		}
		if err = lr40WritePack(filepath.Join(d, fmt.Sprintf("cache-%04d.seg", k)), list[at:j]); err != nil {
			return err
		}
		at = j
	}
	return os.Rename(d, root)
}
func lr40WritePack(path string, list []lr40Frame) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); err == nil {
			err = e
		}
	}()
	var hd [lr40Head]byte
	if _, err := f.Write(hd[:]); err != nil {
		return err
	}
	var at uint32 = lr40Head
	rows := make([]lr40Range, 0, len(list))
	for _, e := range list {
		n := uint32(len(e.body))
		rows = append(rows, lr40Range{e.key, lr40Span{off: at, n: n}})
		if _, err := f.Write(e.body); err != nil {
			return err
		}
		at += n
	}
	slices.SortFunc(rows, lr40Less)
	idx := make([]byte, 0, lr40RowSize*len(rows))
	for _, r := range rows {
		idx = append(idx, r.key[:]...)
		idx = binary.LittleEndian.AppendUint32(idx, r.at.off)
		idx = binary.LittleEndian.AppendUint32(idx, r.at.n)
	}
	if _, err := f.Write(idx); err != nil {
		return err
	}
	copy(hd[:8], lr40PackMagic)
	binary.LittleEndian.PutUint64(hd[8:16], uint64(at))
	binary.LittleEndian.PutUint64(hd[16:24], uint64(len(rows)))
	binary.LittleEndian.PutUint32(hd[24:28], crc32.Checksum(idx, lr40CRC))
	_, err = f.WriteAt(hd[:], 0)
	return err
}
func lr40LoadPack(f *os.File, ord uint32) ([]lr40Range, error) {
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	size := fi.Size()
	if size < lr40Head || size > lr40MaxFile {
		return nil, lr40Invalid
	}
	var hd [lr40Head]byte
	if _, err := f.ReadAt(hd[:], 0); err != nil {
		return nil, err
	}
	if string(hd[:8]) != lr40PackMagic || binary.LittleEndian.Uint32(hd[28:32]) != 0 {
		return nil, lr40Invalid
	}
	at, n := binary.LittleEndian.Uint64(hd[8:16]), binary.LittleEndian.Uint64(hd[16:24])
	if at < lr40Head || at > uint64(size) || n == 0 || n > (at-lr40Head)/45 || n > (uint64(size)-at)/lr40RowSize || at+n*lr40RowSize != uint64(size) {
		return nil, lr40Invalid
	}
	b := make([]byte, n*lr40RowSize)
	if _, err := f.ReadAt(b, int64(at)); err != nil {
		return nil, err
	}
	if crc32.Checksum(b, lr40CRC) != binary.LittleEndian.Uint32(hd[24:28]) {
		return nil, lr40Invalid
	}
	rows := make([]lr40Range, 0, n)
	for i := 0; i < len(b); i += lr40RowSize {
		rec := b[i : i+lr40RowSize]
		k, off, l := lr40Key(rec[:32]), binary.LittleEndian.Uint32(rec[32:36]), binary.LittleEndian.Uint32(rec[36:40])
		if off < lr40Head || l < 45 || uint64(off)+uint64(l) > at ||
			(len(rows) > 0 && lr40Compare(rows[len(rows)-1].key, k) >= 0) {
			return nil, lr40Invalid
		}
		rows = append(rows, lr40Range{k, lr40Span{ord, off, l}})
	}
	// The exact ranges also must cover the payload area continuously, avoiding
	// ambiguous overlap in subsequent aligned free-page accounting.
	sorted := slices.Clone(rows)
	slices.SortFunc(sorted, func(a, b lr40Range) int { return int(a.at.off) - int(b.at.off) })
	next := uint64(lr40Head)
	for _, r := range sorted {
		if uint64(r.at.off) != next {
			return nil, lr40Invalid
		}
		next += uint64(r.at.n)
	}
	if next != at {
		return nil, lr40Invalid
	}
	return rows, nil
}
func lr40Open(root string, hash, keep bool) (s *lr40Lookup, err error) {
	files, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	if len(files) > lr40MaxPacks {
		return nil, lr40Invalid
	}
	x := &lr40Lookup{root: root}
	defer func() {
		if err != nil {
			x.close()
		}
	}()
	for _, de := range files {
		if !de.Type().IsRegular() || filepath.Ext(de.Name()) != ".seg" {
			return nil, lr40Invalid
		}
		full := filepath.Join(root, de.Name())
		f, err := os.Open(full)
		if err != nil {
			return nil, err
		}
		rows, err := lr40LoadPack(f, uint32(len(x.dirFiles)))
		if err != nil {
			f.Close()
			return nil, err
		}
		x.index = append(x.index, rows...)
		x.dirFiles = append(x.dirFiles, full)
		if keep {
			x.fd = append(x.fd, f)
		} else {
			f.Close()
		}
	}
	slices.SortFunc(x.index, lr40Less)
	for i := 1; i < len(x.index); i++ {
		if x.index[i-1].key == x.index[i].key {
			return nil, lr40Invalid
		}
	}
	if hash {
		x.lookup = make(map[lr40Key]lr40Span, len(x.index))
		for _, r := range x.index {
			x.lookup[r.key] = r.at
		}
		x.index = nil
	}
	return x, nil
}
func (s *lr40Lookup) close() {
	for _, f := range s.fd {
		f.Close()
	}
	s.fd = nil
}
func (s *lr40Lookup) span(k lr40Key) (lr40Span, bool) {
	if s.lookup != nil {
		v, ok := s.lookup[k]
		return v, ok
	}
	i, ok := slices.BinarySearchFunc(s.index, k, func(r lr40Range, k lr40Key) int { return lr40Compare(r.key, k) })
	if !ok {
		return lr40Span{}, false
	}
	return s.index[i].at, true
}
func (s *lr40Lookup) readFrame(k lr40Key) ([]byte, error) {
	p, ok := s.span(k)
	if !ok {
		return nil, lr40Missing
	}
	var r io.ReaderAt
	if len(s.fd) > 0 {
		r = s.fd[p.pack]
	} else {
		f, err := os.Open(s.dirFiles[p.pack])
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	b := make([]byte, p.n)
	if _, err := r.ReadAt(b, int64(p.off)); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *lr40Lookup) get(k lr40Key) ([]byte, error) {
	b, e := s.readFrame(k)
	if e != nil {
		return nil, e
	}
	if !lr40CheckFrame(b, k) {
		return nil, lr40Invalid
	}
	return b, nil
}
func lr40Loose(root string, k lr40Key) ([]byte, error) {
	f, err := os.ReadFile(filepath.Join(root, hex.EncodeToString(k[:])))
	if err != nil {
		return nil, err
	}
	if !lr40CheckFrame(f, k) {
		return nil, lr40Invalid
	}
	return f, nil
}
func lr40Usage(root string) (out lr40Foot, err error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return out, err
	}
	for _, de := range entries {
		x, e := de.Info()
		if e != nil {
			return out, e
		}
		out.files++
		out.logical += x.Size()
		actual := x.Sys().(*syscall.Stat_t).Blocks * 512
		out.allocated += actual
		out.charged += max(x.Size(), actual)
	}
	return out, nil
}
