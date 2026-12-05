package main

import (
	"crypto/sha256"
	"encoding/binary"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"slices"
	"syscall"
)

const lr40MaskMagic = "ZL40MS01"
const lr40Page = 4096

type lr40Live struct {
	pack *lr40Lookup
	bits []byte
}

func lr40Bindings(rows []lr40Range) (sum [32]byte) {
	h := sha256.New()
	var x [12]byte
	for _, r := range rows {
		h.Write(r.key[:])
		binary.LittleEndian.PutUint32(x[0:4], r.at.pack)
		binary.LittleEndian.PutUint32(x[4:8], r.at.off)
		binary.LittleEndian.PutUint32(x[8:12], r.at.n)
		h.Write(x[:])
	}
	copy(sum[:], h.Sum(nil))
	return
}
func lr40WriteMask(path string, p *lr40Lookup, live map[lr40Key]bool) (err error) {
	h := lr40Bindings(p.index)
	b := make([]byte, 48+(len(p.index)+7)/8)
	copy(b[:8], lr40MaskMagic)
	binary.LittleEndian.PutUint64(b[8:16], uint64(len(p.index)))
	copy(b[16:48], h[:])
	var marked int
	for i, r := range p.index {
		if live[r.key] {
			b[48+i/8] |= 1 << uint(i%8)
			marked++
		}
	}
	if marked != len(live) {
		return lr40Invalid
	}
	b = binary.LittleEndian.AppendUint32(b, crc32.Checksum(b, lr40CRC))
	f, e := os.CreateTemp(filepath.Dir(path), ".lr40-mask-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
func lr40LoadMask(path string, p *lr40Lookup) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	num := len(p.index)
	want := 52 + (num+7)/8
	b, e := io.ReadAll(io.LimitReader(f, int64(want)+1))
	if e != nil {
		return nil, e
	}
	if len(b) != want || string(b[:8]) != lr40MaskMagic || binary.LittleEndian.Uint64(b[8:16]) != uint64(num) ||
		lr40Key(b[16:48]) != lr40Bindings(p.index) || crc32.Checksum(b[:want-4], lr40CRC) != binary.LittleEndian.Uint32(b[want-4:]) {
		return nil, lr40Invalid
	}
	bits := b[48 : want-4]
	if num%8 != 0 && bits[len(bits)-1]>>uint(num%8) != 0 {
		return nil, lr40Invalid
	}
	return bits, nil
}
func lr40OpenLive(root, mask string) (out *lr40Live, e error) {
	p, e := lr40Open(root, false, true)
	if e != nil {
		return nil, e
	}
	bits, e := lr40LoadMask(mask, p)
	if e != nil {
		p.close()
		return nil, e
	}
	return &lr40Live{p, bits}, nil
}
func (v *lr40Live) isLive(i int) bool { return v.bits[i/8]&(1<<uint(i%8)) != 0 }
func (v *lr40Live) get(k lr40Key) ([]byte, error) {
	idx, ok := slices.BinarySearchFunc(v.pack.index, k, func(r lr40Range, k lr40Key) int { return lr40Compare(r.key, k) })
	if !ok || !v.isLive(idx) {
		return nil, lr40Missing
	}
	return v.pack.get(k)
}

type lr40CleanStats struct {
	runs      int
	requested int64
}

// Only aligned local holes wholly disjoint from retained frames and format
// metadata are eligible. The persisted live mask excludes dead keys first.
// This research path never writes any source frame, cache directory or user data.
func lr40Punch(root, mask string) (out lr40CleanStats, err error) {
	view, e := lr40OpenLive(root, mask)
	if e != nil {
		return out, e
	}
	defer view.pack.close()
	var fs syscall.Statfs_t
	if e = syscall.Statfs(root, &fs); e != nil {
		return out, e
	}
	if fs.Bsize != lr40Page {
		return out, lr40Invalid
	}
	pages := make([][]bool, len(view.pack.dirFiles))
	mark := func(idx int, from, to int64) {
		for i := from / lr40Page; i <= (to-1)/lr40Page; i++ {
			pages[idx][i] = true
		}
	}
	for i, f := range view.pack.fd {
		st, e := f.Stat()
		if e != nil {
			return out, e
		}
		size := st.Size()
		pages[i] = make([]bool, (size+lr40Page-1)/lr40Page)
		var b [8]byte
		if _, e = f.ReadAt(b[:], 8); e != nil {
			return out, e
		}
		at := int64(binary.LittleEndian.Uint64(b[:]))
		if at < lr40Head || at >= size {
			return out, lr40Invalid
		}
		mark(i, 0, lr40Head)
		mark(i, at, size)
	}
	for i, r := range view.pack.index {
		if view.isLive(i) {
			mark(int(r.at.pack), int64(r.at.off), int64(r.at.off)+int64(r.at.n))
		}
	}
	// No qualifying run can include any page occupied by the header,
	// index or a live frame. Never discard a partial physical page.
	for i, a := range pages {
		path := view.pack.dirFiles[i]
		w, e := os.OpenFile(path, os.O_RDWR, 0)
		if e != nil {
			return out, e
		}
		for k := 0; k < len(a); {
			if a[k] {
				k++
				continue
			}
			j := k + 1
			for j < len(a) && !a[j] {
				j++
			}
			off, n := int64(k)*lr40Page, int64(j-k)*lr40Page
			if e = syscall.Fallocate(int(w.Fd()), 0x01|0x02, off, n); e != nil {
				w.Close()
				return out, e
			}
			out.runs++
			out.requested += n
			k = j
		}
		if e = w.Sync(); e != nil {
			w.Close()
			return out, e
		}
		if e = w.Close(); e != nil {
			return out, e
		}
	}
	return out, nil
}
