from pathlib import Path
import sys

p=Path("zeros3.go")
s=p.read_text()

def edit(old,new):
    global s
    assert s.count(old)==1, old
    s=s.replace(old,new)

if sys.argv[1]=='spanfd':
    edit('''	// The record header, block header and table come first; the block count follows from the lengths.
	head :=''', '''	var reader io.ReaderAt
	if w == nil {
		f, err := openPack(path)
		if err != nil {
			return nil, 0, fmt.Errorf("pack: reading chunk %x: %w", sum, err)
		}
		defer f.Close()
		reader = f
	} else {
		reader = packReader{w, path}
	}
	// The record header, block header and table come first; the block count follows from the lengths.
	head :=''')
    edit('if err := w.readAt(path, head, int64(loc.off)-packRecordHeaderSize); err != nil {',
         'if _, err := reader.ReadAt(head, int64(loc.off)-packRecordHeaderSize); err != nil {')
    edit('return st.decodeSpan(sum, loc, b, off, end, packReader{w, path}, t0, tr)',
         'return st.decodeSpan(sum, loc, b, off, end, reader, t0, tr)')
elif sys.argv[1]=='spanpool':
    edit('''	out := make([]byte, hi-lo)
	for i := first; i <= last; i++ {
		blo, bhi := b.blockSpan(i, loc.logical)
		if err := b.decodeBlock(i, payload[b.offs[i]-p0:b.offs[i]-p0+int(b.lens[i]&^packBlockRaw)], dict, out[blo-lo:bhi-lo], true, nil); err != nil {''','''	out := make([]byte, hi-lo)
	// A native block copies its output into out before returning. Its
	// history is private to this synchronous span, never retained by out.
	var wp *[]byte
	for i := first; i <= last; i++ {
		blo, bhi := b.blockSpan(i, loc.logical)
		var win []byte
		if b.coder == packCoderLZRC && b.lens[i]&packBlockRaw == 0 {
			if wp == nil {
				wp, _ = lzrcWindows.Get().(*[]byte)
				if wp == nil {
					wp = new([]byte)
				}
				defer lzrcWindows.Put(wp)
			}
			n := len(dict.data) + bhi - blo
			win = slices.Grow((*wp)[:0], n)[:n]
			*wp = win
		}
		if err := b.decodeBlock(i, payload[b.offs[i]-p0:b.offs[i]-p0+int(b.lens[i]&^packBlockRaw)], dict, out[blo-lo:bhi-lo], true, win); err != nil {''')
elif sys.argv[1]=='copy':
    edit('''	s := op - dist
	if dist >= length {
		copy(out[op:op+length], out[s:s+length])
	} else {
		for i := range length {
			out[op+i] = out[s+i]
		}
	}
	return true''','''	s := op - dist
	if dist >= length {
		copy(out[op:op+length], out[s:s+length])
	} else if length >= 32 && dist == 1 {
		dst := out[op : op+length]
		word := uint64(out[s]) * 0x0101010101010101
		for len(dst) >= 8 {
			binary.LittleEndian.PutUint64(dst, word)
			dst = dst[8:]
		}
		for i := range dst {
			dst[i] = byte(word)
		}
	} else if dist > 0 && length >= 32 && dist <= length/2 {
		dst := out[op : op+length]
		n := copy(dst, out[s:op])
		for n < len(dst) {
			n += copy(dst[n:], dst[:n])
		}
	} else {
		for i := range length {
			out[op+i] = out[s+i]
		}
	}
	return true''')
else:
    raise SystemExit("unknown variant")
p.write_text(s)
