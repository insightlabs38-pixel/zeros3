package main

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"sort"
	"strconv"
	"unicode/utf8"
)

type variantStats5077 struct {
	Nodes               int `json:"nodes"`
	Depth               int `json:"max_depth"`
	NonCanonical        int `json:"noncanonical_object_order"`
	NonMonotonicObject  int `json:"nonmonotonic_object"`
	NonMonotonicArray   int `json:"nonmonotonic_array"`
	DuplicateDictionary int `json:"duplicate_dictionary"`
}

func vu5077(b []byte, i, w int) (int, error) {
	if i < 0 || w < 1 || w > 4 || i > len(b)-w {
		return 0, fmt.Errorf("integer extent")
	}
	var n uint32
	for j := 0; j < w; j++ {
		n |= uint32(b[i+j]) << uint(j*8)
	}
	return int(n), nil
}
func vm5077(b []byte) ([]string, int, error) {
	if len(b) < 3 || b[0]&15 != 1 {
		return nil, 0, fmt.Errorf("metadata")
	}
	w := int(b[0]>>6) + 1
	n, e := vu5077(b, 1, w)
	if e != nil || n < 0 || n > (len(b)-1-w)/w-1 {
		return nil, 0, fmt.Errorf("metadata count")
	}
	p := 1 + w + (n+1)*w
	keys := make([]string, n)
	seen := map[string]bool{}
	dup := 0
	prev := 0
	if a, e := vu5077(b, 1+w, w); e != nil || a != 0 {
		return nil, 0, fmt.Errorf("first offset")
	}
	for i := 0; i < n; i++ {
		z, e := vu5077(b, 1+w+(i+1)*w, w)
		if e != nil || z < prev || z > len(b)-p {
			return nil, 0, fmt.Errorf("metadata offset")
		}
		v := b[p+prev : p+z]
		if !utf8.Valid(v) {
			return nil, 0, fmt.Errorf("dictionary UTF8")
		}
		keys[i] = string(v)
		if seen[keys[i]] {
			dup++
		}
		seen[keys[i]] = true
		if i > 0 && b[0]&16 != 0 && keys[i] <= keys[i-1] {
			return nil, 0, fmt.Errorf("sorted dictionary")
		}
		prev = z
	}
	if prev != len(b)-p {
		return nil, 0, fmt.Errorf("metadata trailing bytes")
	}
	return keys, dup, nil
}
func signed5077(b []byte) string {
	var n int64
	switch len(b) {
	case 1:
		n = int64(int8(b[0]))
	case 2:
		n = int64(int16(binary.LittleEndian.Uint16(b)))
	case 4:
		n = int64(int32(binary.LittleEndian.Uint32(b)))
	case 8:
		n = int64(binary.LittleEndian.Uint64(b))
	default:
		q := make([]byte, len(b))
		for i := range b {
			q[len(b)-i-1] = b[i]
		}
		z := new(big.Int).SetBytes(q)
		if b[len(b)-1]&0x80 != 0 {
			z.Sub(z, new(big.Int).Lsh(big.NewInt(1), uint(len(b)*8)))
		}
		return z.String()
	}
	return strconv.FormatInt(n, 10)
}
func vv5077(b []byte, keys []string, stats *variantStats5077, depth int) (map[string]any, error) {
	bad := func(why string) (map[string]any, error) { return nil, fmt.Errorf("variant: %s", why) }
	if len(b) == 0 || depth > 128 {
		return bad("empty/depth")
	}
	stats.Nodes++
	stats.Depth = max(stats.Depth, depth)
	k, h := int(b[0]&3), int(b[0]>>2)
	data := b[1:]
	if k == 1 {
		if len(data) != h || !utf8.Valid(data) {
			return bad("short string")
		}
		return map[string]any{"t": "string", "v": string(data)}, nil
	}
	if k == 0 {
		if h <= 2 {
			if len(data) != 0 {
				return bad("zero-byte primitive")
			}
			return map[string]any{"t": []string{"variant-null", "true", "false"}[h]}, nil
		}
		switch h {
		case 3, 4, 5, 6:
			w := 1 << uint(h-3)
			if len(data) != w {
				return bad("int extent")
			}
			return map[string]any{"t": "int", "width": w, "v": signed5077(data)}, nil
		case 7, 14:
			w := 8
			if h == 14 {
				w = 4
			}
			if len(data) != w {
				return bad("float extent")
			}
			return map[string]any{"t": "float", "width": w, "bits": hex.EncodeToString(data)}, nil
		case 8, 9, 10:
			w := 4 << uint(h-8)
			if len(data) != w+1 || data[0] > 38 {
				return bad("decimal extent/scale")
			}
			return map[string]any{"t": "decimal", "width": w, "scale": int(data[0]), "unscaled": signed5077(data[1:])}, nil
		case 11, 12, 13, 17, 18, 19:
			w := 8
			if h == 11 {
				w = 4
			}
			if len(data) != w {
				return bad("temporal extent")
			}
			name := map[int]string{11: "date-days", 12: "timestamp-micros", 13: "timestamp-ntz-micros", 17: "time-micros", 18: "timestamp-nanos", 19: "timestamp-ntz-nanos"}[h]
			return map[string]any{"t": name, "v": signed5077(data)}, nil
		case 15, 16:
			n, e := vu5077(data, 0, 4)
			if e != nil || n != len(data)-4 {
				return bad("long extent")
			}
			if h == 15 {
				return map[string]any{"t": "binary", "hex": hex.EncodeToString(data[4:])}, nil
			}
			if !utf8.Valid(data[4:]) {
				return bad("UTF8")
			}
			return map[string]any{"t": "string", "v": string(data[4:])}, nil
		case 20:
			if len(data) != 16 {
				return bad("uuid")
			}
			return map[string]any{"t": "uuid", "hex": hex.EncodeToString(data)}, nil
		default:
			return bad("unsupported primitive")
		}
	}
	w := h&3 + 1
	nw := 1
	if k == 2 && h&16 != 0 || k == 3 && h&4 != 0 {
		nw = 4
	}
	count, e := vu5077(data, 0, nw)
	if e != nil || count < 0 {
		return bad("count")
	}
	p := nw
	var names []string
	if k == 2 {
		iw := (h>>2)&3 + 1
		if count > (len(data)-p)/(iw+w) {
			return bad("object geometry")
		}
		names = make([]string, count)
		seen := map[string]bool{}
		noncanonical := false
		for i := 0; i < count; i++ {
			id, e := vu5077(data, p+i*iw, iw)
			if e != nil || id < 0 || id >= len(keys) {
				return bad("dictionary index")
			}
			name := keys[id]
			if seen[name] {
				return bad("duplicate object key")
			}
			seen[name] = true
			names[i] = name
			if i > 0 && name <= names[i-1] {
				noncanonical = true
			}
		}
		if noncanonical {
			stats.NonCanonical++
		}
		p += count * iw
	}
	if count > (len(data)-p)/w-1 {
		return bad("offset geometry")
	}
	off := make([]int, count+1)
	for i := range off {
		off[i], e = vu5077(data, p+i*w, w)
		if e != nil {
			return bad("offset")
		}
	}
	p += (count + 1) * w
	end := off[count]
	if end != len(data)-p {
		return bad("container exact extent")
	}
	if count == 0 {
		if end != 0 {
			return bad("empty extent")
		}
		if k == 2 {
			return map[string]any{"t": "object", "v": map[string]any{}}, nil
		}
		return map[string]any{"t": "array", "v": []any{}}, nil
	}
	nonmono := false
	for i := 0; i < count; i++ {
		if off[i] < 0 || off[i] >= end {
			return bad("offset outside")
		}
		if i > 0 && off[i] < off[i-1] {
			nonmono = true
		}
	}
	if nonmono {
		if k == 2 {
			stats.NonMonotonicObject++
		} else {
			stats.NonMonotonicArray++
		}
	}
	physical := append([]int(nil), off[:count]...)
	sort.Ints(physical)
	if physical[0] != 0 {
		return bad("prefix")
	}
	ends := make(map[int]int, count)
	for i, x := range physical {
		z := end
		if i+1 < count {
			z = physical[i+1]
		}
		if z <= x {
			return bad("overlap")
		}
		ends[x] = z
	}
	vals := make([]any, count)
	for i, x := range off[:count] {
		q, e := vv5077(data[p+x:p+ends[x]], keys, stats, depth+1)
		if e != nil {
			return nil, e
		}
		vals[i] = q
	}
	if k == 3 {
		return map[string]any{"t": "array", "v": vals}, nil
	}
	obj := make(map[string]any, count)
	for i, n := range names {
		obj[n] = vals[i]
	}
	return map[string]any{"t": "object", "v": obj}, nil
}
func decode5077(m, v []byte) (map[string]any, variantStats5077, error) {
	var st variantStats5077
	keys, dup, e := vm5077(m)
	if e != nil {
		return nil, st, e
	}
	st.DuplicateDictionary = dup
	q, e := vv5077(v, keys, &st, 0)
	return q, st, e
}
