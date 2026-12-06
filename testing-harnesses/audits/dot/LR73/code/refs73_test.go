package main

import (
	"bytes"
	"fmt"
	"sort"
	"testing"
)

const (
	shufRefs73 byte = ordFrag73 + iota + 1
	dictRefs73
)

func transposeRefs73(b []byte, w int, inverse bool) []byte {
	n := len(b) / w
	y := make([]byte, len(b))
	for col := 0; col < w; col++ {
		for row := 0; row < n; row++ {
			i, j := col*n+row, row*w+col
			if inverse {
				i, j = j, i
			}
			y[i] = b[j]
		}
	}
	copy(y[n*w:], b[n*w:])
	return y
}
func atomRefs73(b []byte, w int) []byte {
	f := map[string]int{}
	for i := 0; i+w <= len(b); i += w {
		f[string(b[i:i+w])]++
	}
	var keys []choice73
	for k, n := range f {
		score := n*(w-1) - w
		if n >= 3 && score > 0 {
			keys = append(keys, choice73{k, n, score})
		}
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].score != keys[j].score {
			return keys[i].score > keys[j].score
		}
		return keys[i].key < keys[j].key
	})
	keys = keys[:min(len(keys), 63)]
	data := put73(nil, len(keys))
	m := map[string]byte{}
	for j, k := range keys {
		data = append(data, k.key...)
		m[k.key] = byte(j + 1)
	}
	i := 0
	for ; i+w <= len(b); i += w {
		q := b[i : i+w]
		tag := m[string(q)]
		data = append(data, tag)
		if tag == 0 {
			data = append(data, q...)
		}
	}
	return append(data, b[i:]...)
}
func restoreAtoms73(b []byte, w, n int) ([]byte, error) {
	r := reader73{b: b}
	z := r.num(63)
	d := r.take(w * z)
	if z == 0 || r.err != nil {
		return nil, fmt.Errorf("reference tile dictionary")
	}
	out := make([]byte, 0, n)
	for i := 0; i+w <= n; i += w {
		t := r.take(1)
		if len(t) == 0 || int(t[0]) > z {
			return nil, fmt.Errorf("reference tile id")
		}
		if t[0] == 0 {
			out = append(out, r.take(w)...)
		} else {
			j := int(t[0]-1) * w
			out = append(out, d[j:j+w]...)
		}
	}
	out = append(out, r.take(n%w)...)
	if r.err != nil || len(r.b) != 0 || len(out) != n {
		return nil, fmt.Errorf("reference tiles extent")
	}
	return out, nil
}
func packRefs73(part []byte, mode byte, w int) ([]byte, int, error) {
	var s [repCLNumStreams][]byte
	raw, e := repIXSplitCompInto(part, s[:])
	if e != nil {
		return nil, 0, e
	}
	b := s[repCLStE]
	if len(b) < 20 {
		return nil, 0, nil
	}
	data := transposeRefs73(b, w, false)
	if mode == dictRefs73 {
		data = atomRefs73(b, w)
	}
	if len(data) == 0 {
		return nil, 0, nil
	}
	result := append(bytes.Clone(magic73), mode, byte(w))
	result = put73(result, len(b))
	s[repCLStE] = data
	return append(result, repIXPackComp(raw, s[:])...), len(b), nil
}
func unpackRefs73(r *reader73, mode byte) ([]byte, error) {
	h := r.take(1)
	if len(h) != 1 || h[0] < 2 || h[0] > 6 {
		return nil, fmt.Errorf("reference tile width")
	}
	n := r.num(max73)
	var s [repCLNumStreams][]byte
	raw, e := repIXSplitCompInto(r.b, s[:])
	if e != nil || r.err != nil {
		return nil, fmt.Errorf("reference tile component")
	}
	v := s[repCLStE]
	w := int(h[0])
	if mode == dictRefs73 {
		v, e = restoreAtoms73(v, w, n)
	} else if len(v) != n {
		e = fmt.Errorf("reference tile bytes")
	} else {
		v = transposeRefs73(v, w, true)
	}
	if e != nil {
		return nil, e
	}
	s[repCLStE] = v
	return repIXPackComp(raw, s[:]), nil
}
func TestLR73RefTiles(t *testing.T) {
	b := bytes.Repeat([]byte{3, 2, 1, 7, 6, 5, 3, 2, 1}, 50)
	b = append(b, 0x42, 0xff)
	for w := 2; w <= 6; w++ {
		var streams [repCLNumStreams][]byte
		streams[repCLStE] = b
		streams[0] = []byte{1, 3, 7}
		part := repIXPackComp([]byte{1, 2, 3, 4}, streams[:])
		for _, m := range []byte{shufRefs73, dictRefs73} {
			q, n, e := packRefs73(part, m, w)
			if e != nil || n != len(b) {
				t.Fatal(w, m, n, e)
			}
			x, e := decodePart73(q, nil)
			if e != nil || !bytes.Equal(x, part) {
				t.Fatal(w, m, e)
			}
		}
	}
}
