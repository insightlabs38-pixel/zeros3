package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"slices"
)

// Two equally bounded request-local cache lanes. Helper bytes are only admitted
// after native slice() has matched the sealed digest; failures are never cached.
// The reference keeps the exact native GF decode and post-decode digest checks.
type helper760 struct {
	r                           *protReader
	helpers                     map[[2]int][]byte
	helperCap, requestCap, hits int
}

func (h *helper760) slice(j, s int) []byte {
	// The native slice source refuses a column with no sealed digest.
	// A reconstructed output without its own digest is never a new helper.
	if h.r.sums[j] == nil {
		return nil
	}
	key := [2]int{j, s}
	if b, ok := h.r.cache[key]; ok {
		return b
	}
	if b, ok := h.helpers[key]; ok {
		h.hits++
		return b
	}
	return h.r.slice(j, s)
}
func (h *helper760) remember(j, s int, b []byte) {
	if b == nil || h.helperCap == 0 {
		return
	}
	k := [2]int{j, s}
	if _, ok := h.r.cache[k]; ok {
		return
	}
	if _, ok := h.helpers[k]; ok {
		return
	}
	if len(h.helpers) >= h.helperCap {
		clear(h.helpers)
	}
	h.helpers[k] = b
}
func (h *helper760) row(s int, need []int) (map[int][]byte, error) {
	r := h.r
	out := map[int][]byte{}
	var lost []int
	for _, j := range need {
		if lo, hi := r.g.span(j, s); lo == hi {
			continue
		}
		if b := h.slice(j, s); b != nil {
			out[j] = b
		} else {
			lost = append(lost, j)
		}
	}
	if len(lost) == 0 {
		return out, nil
	}
	var use []int
	got := make([][]byte, 0, r.g.k)
	for j := 0; j < r.g.k+r.g.m && len(use) < r.g.k; j++ {
		b, ok := out[j]
		if lo, hi := r.g.span(j, s); lo == hi {
			ok = true
		}
		if !ok && !slices.Contains(lost, j) {
			b = h.slice(j, s)
			ok = b != nil
		}
		if ok {
			use = append(use, j)
			got = append(got, b)
		}
	}
	if len(use) < r.g.k {
		return nil, fmt.Errorf("protect: %d of %d needed columns are intact in slice row %d", len(use), r.g.k, s)
	}
	inv, e := protDecoder(r.g.k, use)
	if e != nil {
		return nil, e
	}
	lo, hi := r.g.span(0, s)
	for _, j := range lost {
		v := make([]byte, hi-lo)
		for t := range use {
			protMulAdd(v, got[t], inv[j][t])
		}
		a, b := r.g.span(j, s)
		v = v[:b-a]
		if r.sums[j] != nil && sha256.Sum256(v) != r.sums[j][s] {
			return nil, fmt.Errorf("protect: column %d decodes to other bytes in slice row %d", j, s)
		}
		out[j] = v
	}
	for i, j := range use {
		if !slices.Contains(need, j) {
			h.remember(j, s, got[i])
		}
	}
	return out, nil
}
func (h *helper760) ReadAt(p []byte, off int64) (int, error) {
	r := h.r
	n := 0
	for n < len(p) {
		pos := off + int64(n)
		if pos >= r.g.size {
			return n, io.EOF
		}
		j, in := int(pos/r.g.colLen()), pos%r.g.colLen()
		key := [2]int{j, int(in / r.g.slice)}
		b, ok := r.cache[key]
		if !ok {
			got, e := h.row(key[1], []int{j})
			if e != nil {
				return n, e
			}
			b = got[j]
			if len(r.cache) >= h.requestCap {
				clear(r.cache)
			}
			// A verified helper may become a requested slice. Transfer ownership to
			// avoid charging the same live byte slice twice.
			delete(h.helpers, key)
			r.cache[key] = b
		}
		n += copy(p[n:], b[in%r.g.slice:])
	}
	return n, nil
}
