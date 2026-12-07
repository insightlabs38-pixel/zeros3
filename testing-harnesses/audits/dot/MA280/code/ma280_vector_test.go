package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func vecWrite280(fd uintptr, i []syscall.Iovec, off int64, limit int) error {
	for len(i) > 0 {
		send := len(i)
		if limit > 0 && send > limit {
			send = limit
		}
		n, _, eno := syscall.Syscall6(syscall.SYS_PWRITEV, fd, uintptr(unsafe.Pointer(&i[0])), uintptr(send), uintptr(off), 0, 0)
		runtime.KeepAlive(i)
		if eno == syscall.EINTR {
			continue
		}
		if eno != 0 {
			return eno
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		off += int64(n)
		for n > 0 && len(i) > 0 {
			m := uintptr(i[0].Len)
			if n >= m {
				n -= m
				i = i[1:]
				continue
			}
			i[0].Base = (*byte)(unsafe.Add(unsafe.Pointer(i[0].Base), n))
			i[0].SetLen(int(m - n))
			n = 0
		}
		if n != 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}
func TestMA280ScatterVsOwnedContiguous(t *testing.T) {
	for _, v := range [][2]int{{4, 128}, {64, 128}, {32, 4096}, {64, 65536}} {
		n, w := v[0], v[1]
		rs := make([]segRecord, n)
		var total int
		for i := range rs {
			data := make([]byte, w+i%9)
			for j := range data {
				data[j] = byte(i*3 + j/59 + j)
			}
			rs[i] = segRecord{sum: sha256.Sum256(data), data: data}
			total += packRecordHeaderSize + len(data)
		}
		want := make([]byte, total)
		pointer := 0
		for _, r := range rs {
			e := packEntry{sha: r.sum, stored: uint32(len(r.data)), logical: uint32(len(r.data)), codec: packCodecRaw}
			start := pointer + packRecordHeaderSize
			putPackRecordHeader(want[pointer:start], e)
			pointer = start + len(r.data)
			copy(want[start:pointer], r.data)
		}
		wantSHA := sha256.Sum256(want)
		dir := t.TempDir()
		file, e := os.OpenFile(filepath.Join(dir, "pack-bytes"), os.O_CREATE|os.O_RDWR, 0600)
		if e != nil {
			t.Fatal(e)
		}
		var offset int64
		linear := make([]byte, total)
		heads := make([][packRecordHeaderSize]byte, n)
		vectors := make([]syscall.Iovec, 2*n)
		for _, syncIt := range []bool{false, true} {
			for rep := range 9 {
				for j := range 3 {
					arm := (rep + j) % 3
					var proof [32]byte
					now := time.Now()
					if arm != 1 {
						pointer := 0
						for _, r := range rs {
							e := packEntry{sha: r.sum, stored: uint32(len(r.data)), logical: uint32(len(r.data)), codec: packCodecRaw}
							start := pointer + packRecordHeaderSize
							putPackRecordHeader(linear[pointer:start], e)
							pointer = start + len(r.data)
							copy(linear[start:pointer], r.data)
						}
						_, e = file.WriteAt(linear, offset)
						proof = sha256.Sum256(linear)
					} else {
						hs := sha256.New()
						for i, r := range rs {
							e := packEntry{sha: r.sum, stored: uint32(len(r.data)), logical: uint32(len(r.data)), codec: packCodecRaw}
							putPackRecordHeader(heads[i][:], e)
							vectors[2*i].Base = &heads[i][0]
							vectors[2*i].SetLen(packRecordHeaderSize)
							vectors[2*i+1].Base = &r.data[0]
							vectors[2*i+1].SetLen(len(r.data))
						}
						limit := 0
						if rep == 0 {
							limit = 3
						} // independent short vector submissions on the same file
						e = vecWrite280(file.Fd(), vectors, offset, limit)
						for i, r := range rs {
							_, _ = hs.Write(heads[i][:])
							_, _ = hs.Write(r.data)
						}
						hs.Sum(proof[:0])
					}
					if e != nil || proof != wantSHA {
						t.Fatal(n, w, arm, e)
					}
					if syncIt {
						if e = file.Sync(); e != nil {
							t.Fatal(e)
						}
					}
					ns := time.Since(now).Nanoseconds()
					got := make([]byte, total)
					if _, e = file.ReadAt(got, offset); e != nil || !bytes.Equal(want, got) {
						t.Fatal("exact write", n, w, arm, e)
					}
					fmt.Printf("MA280 %d %d %v %d %d %d %d\n", n, w, syncIt, rep, arm, total, ns)
					offset += int64(total)
				}
			}
		}
		if e = file.Close(); e != nil {
			t.Fatal(e)
		}
		if e = os.Remove(file.Name()); e != nil {
			t.Fatal(e)
		}
	}
}
