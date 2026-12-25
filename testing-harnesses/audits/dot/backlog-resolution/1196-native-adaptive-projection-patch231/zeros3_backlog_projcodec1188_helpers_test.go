package main

import (
	"bytes"
	"syscall"
)

func cpu1188() int64 {
	var r syscall.Rusage
	syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return 1e9*(r.Utime.Sec+r.Stime.Sec) + (r.Utime.Usec+r.Stime.Usec)*1e3
}
func bitmap1188(dst, src []byte, w int) []byte {
	n := len(src) / w
	head := (n + 7) / 8
	dst = append(dst[:0], make([]byte, head)...)
	var zero [32]byte
	for i := 0; i < n; i++ {
		x := src[i*w : (i+1)*w]
		if !bytes.Equal(x, zero[:w]) {
			dst[i/8] |= 1 << uint(i%8)
			dst = append(dst, x...)
		}
	}
	return dst
}
func unbitmap1188(dst, src []byte, n, w int) []byte {
	h := (n + 7) / 8
	dst = append(dst[:0], make([]byte, n*w)...)
	at := h
	for i := 0; i < n; i++ {
		if src[i/8]&(1<<uint(i%8)) != 0 {
			copy(dst[i*w:(i+1)*w], src[at:at+w])
			at += w
		}
	}
	if at != len(src) {
		panic("exact known reference length")
	}
	return dst
}
