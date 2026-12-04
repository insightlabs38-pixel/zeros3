package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"math"
)

func lr18ScanDirect(dst []bundleChunkDesc, data []byte) (pre, post []byte, out []bundleChunkDesc, total int64, ok bool) {
	out = dst
	if bytes.HasPrefix(data, []byte(manifestBinMagic)) {
		return
	}
	k := bytes.Index(data, servedChunksKey)
	if k < 0 {
		return
	}
	// A second "chunks" member (any shape) would override this list in encoding/json.
	if bytes.Count(data, servedChunksName) != 1 {
		return
	}
	pre = data[:k+len(servedChunksKey)-1] // ... "chunks":
	p := k + len(servedChunksKey)
	if p >= len(data) {
		return
	}
	if data[p] == ']' {
		return pre, data[p+1:], out, total, true
	}
	for {
		if !bytes.HasPrefix(data[p:], servedRecHead) {
			return
		}
		p += len(servedRecHead)
		if p+64 > len(data) {
			return
		}
		var d [32]byte
		for i := 0; i < 32; i++ {
			hi, lo := servedHexVal[data[p+2*i]], servedHexVal[data[p+2*i+1]]
			if hi|lo == 0xff || hi > 15 || lo > 15 {
				return
			}
			d[i] = hi<<4 | lo
		}
		p += 64
		if !bytes.HasPrefix(data[p:], servedRecMid) {
			return
		}
		p += len(servedRecMid)
		start := p
		var n int64
		for p < len(data) && data[p] >= '0' && data[p] <= '9' {
			if p-start >= 18 {
				return
			}
			n = n*10 + int64(data[p]-'0')
			p++
		}
		if p == start || (data[start] == '0' && p-start > 1) || p >= len(data) || data[p] != '}' {
			return
		}
		p++
		if n < 1 || n > cdcMaxChunkSize || len(out) >= maxBundleChunkOccurrences || total > math.MaxInt64-n {
			return
		}
		total += n
		out = append(out, bundleChunkDesc{sha: d, length: uint32(n)})
		if p >= len(data) {
			return
		}
		switch data[p] {
		case ',':
			p++
		case ']':
			return pre, data[p+1:], out, total, true
		default:
			return
		}
	}
}

// Revalidate the complete canonical non-chunk representation before using
// a projected array. On any uncertainty, use the stock full parser.
func lr18DirectRows(out []bundleChunkDesc, v lr18Manifest) ([]bundleChunkDesc, bool, error) {
	pre, post, direct, total, ok := lr18ScanDirect(out, v.raw)
	if !ok {
		return nil, false, nil
	}
	splice := make([]byte, 0, len(pre)+2+len(post))
	splice = append(append(append(splice, pre...), '[', ']'), post...)
	var m manifestV1
	if e := json.Unmarshal(splice, &m); e != nil {
		return nil, false, nil
	}
	canonical, e := json.Marshal(m)
	if e != nil || !bytes.Equal(canonical, splice) {
		return nil, false, nil
	}
	if e = lr18JSONRules(m, v.id); e != nil {
		return nil, true, e
	}
	if total != m.TotalLength {
		return nil, true, bundleErr("manifest %s: chunk lengths sum to %d, want total_length %d", v.id, total, m.TotalLength)
	}
	return direct, true, nil
}

func lr18Dispatch(out []bundleChunkDesc, v lr18Manifest) ([]bundleChunkDesc, bool, error) {
	bin := bytes.HasPrefix(v.raw, []byte(manifestBinMagic))
	// Avoid canonical setup on the small objects that lost in the isolated
	// benchmark, or on pretty-printed JSON that will need a stock fallback.
	if bin && len(v.raw) < 512 || !bin && (len(v.raw) < 8192 || v.raw[0] != '{' || v.raw[1] != '"') {
		x, e := lr18Stock(out, v)
		return x, false, e
	}
	if sha256.Sum256(v.raw) != v.want {
		return nil, false, bundleErr("manifest %s does not match its recorded sha256", v.id)
	}
	if !bin {
		if x, ok, e := lr18DirectRows(out, v); ok || e != nil {
			return x, ok, e
		}
		x, e := lr18Stock(out, v)
		return x, false, e
	}
	m, rows, e := lr18BinaryView(v.raw)
	if e != nil {
		return nil, true, bundleErr("manifest %s is malformed: %v", v.id, e)
	}
	if e = lr18JSONRules(m, v.id); e != nil {
		return nil, true, e
	}
	if len(out)+len(rows)/manifestBinChunk > maxBundleChunkOccurrences {
		return nil, true, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
	}
	for i := 0; i < len(rows); i += manifestBinChunk {
		r := rows[i : i+manifestBinChunk]
		out = append(out, bundleChunkDesc{sha: [32]byte(r[:32]), length: binary.LittleEndian.Uint32(r[32:])})
	}
	return out, true, nil
}
