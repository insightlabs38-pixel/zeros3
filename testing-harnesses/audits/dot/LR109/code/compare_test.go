package main

import "fmt"

func proofRead109(s *Store, mode int, h *packHandles, sum [32]byte, expected uint32) error {
	if mode == 0 {
		return s.checkBaseRef(sum, expected)
	}
	var n int64
	var err error
	if mode == 1 {
		h.expected103 = int64(expected)
		var b []byte
		b, err = s.casReadH(sum, nil, h)
		n = int64(len(b))
	} else {
		_, err = s.casReadInternal(sum, nil, h, true, &n)
	}
	if err != nil {
		// Retain the original virtual-body and error path on failed local proof.
		return s.checkBaseRef(sum, expected)
	}
	if n != int64(expected) {
		return bundleErr("base chunk %x is %d bytes in the store but %d in the delta", sum, n, expected)
	}
	return nil
}

func report109Error(e error) string {
	if e == nil {
		return "OK"
	}
	return fmt.Sprintf("%v", e)
}
