package main

/*
#cgo LDFLAGS: -lzstd
#include <zstd.h>
*/
import "C"
import (
	"errors"
	"unsafe"
)

func zptr(b []byte) unsafe.Pointer {
	if len(b) == 0 {
		return nil
	}
	return unsafe.Pointer(&b[0])
}
func zenc(b []byte, level int) []byte {
	x := make([]byte, int(C.ZSTD_compressBound(C.size_t(len(b)))))
	n := C.ZSTD_compress(zptr(x), C.size_t(len(x)), zptr(b), C.size_t(len(b)), C.int(level))
	if C.ZSTD_isError(n) != 0 {
		panic(C.GoString(C.ZSTD_getErrorName(n)))
	}
	return x[:int(n)]
}
func zdec(b []byte, n int) ([]byte, error) {
	if n < 0 || n > 1<<24 {
		return nil, errors.New("size")
	}
	out := make([]byte, n)
	k := C.ZSTD_decompress(zptr(out), C.size_t(n), zptr(b), C.size_t(len(b)))
	if C.ZSTD_isError(k) != 0 || int(k) != n {
		return nil, errors.New("zstd frame")
	}
	return out, nil
}
func zversion() string { return C.GoString(C.ZSTD_versionString()) }
