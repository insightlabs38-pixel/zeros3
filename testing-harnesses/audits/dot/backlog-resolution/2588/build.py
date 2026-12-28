from pathlib import Path
import sys,difflib
d=Path(__file__).parent;base=Path(sys.argv[1]).read_text()
# Fill exact observed c-blosc2 raw NaN bits. The enclosing typed reader
# performs its ordinary byte-order conversion, including producer BE data.
helper='''const (
	b2VirtualZero = uint64(0x8100000000000000)
	b2VirtualNaN = uint64(0x8200000000000000)
	b2VirtualUninit = uint64(0x8400000000000000)
)

// b2FillNaN emits the stored Blosc2 NaN pattern (not a dtype-normalized value).
// The external producer uses these little-endian raw bytes even for a B2ND
// dtype declared big-endian. The ordinary typed output path handles byte order.
func b2FillNaN(b []byte, ts int) bool {
	if ts != 4 && ts != 8 || len(b)%ts != 0 {
		return false
	}
	if len(b) == 0 {
		return true
	}
	if ts == 4 {
		binary.LittleEndian.PutUint32(b, 0x7fc00000)
	} else {
		binary.LittleEndian.PutUint64(b, 0x7ff8000000000000)
	}
	for n := ts; n < len(b); {
		n += copy(b[n:], b[:n])
	}
	return true
}

'''
s=base.replace('func b2DecodeBlock(h, p []byte',helper+'func b2DecodeBlock(h, p []byte',1)
i=s.index('func b2DecodeBlock');a=s.index('\t\tcase 3:',i)
s=s[:a]+'''		case 2:
			if len(p) != 0 || !b2FillNaN(out, ts) {
				return bad()
			}
'''+s[a:]
old='''if off == 0x8100000000000000 {
			continue
		}'''
new='''switch off {
		case b2VirtualZero, b2VirtualUninit:
			continue
		case b2VirtualNaN:
			if v.ts != 4 && v.ts != 8 || v.dtype[1] != 'f' {
				return nil, arrayErr("B2ND NaN offset requires float32 or float64")
			}
			continue
		}'''
assert old in s;s=s.replace(old,new,1)
old='''if off == 0x8100000000000000 {
			return make([]byte, v.ts), nil
		}'''
new='''switch off {
		case b2VirtualZero:
			return make([]byte, v.ts), nil
		case b2VirtualNaN:
			b := make([]byte, v.ts)
			if !b2FillNaN(b, v.ts) { return nil, arrayErr("B2ND NaN scalar geometry") }
			return b, nil
		case b2VirtualUninit:
			return nil, arrayErr("selected B2ND chunk is uninitialized")
		}'''
assert old in s;s=s.replace(old,new,1)
old='''if off != 0x8100000000000000 {
			key := [2]uint64{off, uint64(k)}'''
new='''if off == b2VirtualUninit {
			return nil, arrayErr("selected B2ND chunk is uninitialized")
		} else if off == b2VirtualNaN {
			if !b2FillNaN(out[dst:dst+nn], v.ts) { return nil, arrayErr("B2ND NaN selection geometry") }
		} else if off != b2VirtualZero {
			key := [2]uint64{off, uint64(k)}'''
assert old in s;s=s.replace(old,new,1)
old='''LogicalChunks int     `json:"logical_chunks"`
	MetadataBytes int64   `json:"metadata_bytes"`'''
new='''LogicalChunks int     `json:"logical_chunks"`
	MetadataBytes int64   `json:"metadata_bytes"`
	VirtualZero int       `json:"virtual_zero"`
	VirtualNaN int        `json:"virtual_nan"`
	Uninitialized int     `json:"uninitialized"`'''
assert old in s;s=s.replace(old,new,1)
old='''info = B2NDInfo{tree, rd.root.Gen, hex.EncodeToString(rd.root.commit[:]), at, layout, v.dtype, dt.npyDescr(), b2Shape(v.shape), b2Shape(v.chunk), b2Shape(v.block), len(v.offsets), stats.bytes}'''
new='''info = B2NDInfo{Tree: tree, Generation: rd.root.Gen, Commitment: hex.EncodeToString(rd.root.commit[:]), Path: at, Layout: layout, StoredDType: v.dtype, DType: dt.npyDescr(), Shape: b2Shape(v.shape), Chunks: b2Shape(v.chunk), Blocks: b2Shape(v.block), LogicalChunks: len(v.offsets), MetadataBytes: stats.bytes}
	for _, off := range v.offsets {
		switch off {
		case b2VirtualZero:
			info.VirtualZero++
		case b2VirtualNaN:
			info.VirtualNaN++
		case b2VirtualUninit:
			info.Uninitialized++
		}
	}'''
assert old in s;s=s.replace(old,new,1)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
