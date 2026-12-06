from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
flags=set(sys.argv[3].split(','))

def change(a,b):
    global s
    if s.count(a)!=1:
        raise ValueError((s.count(a),a))
    s=s.replace(a,b,1)

if 'head' in flags:
    a='''	head := make([]byte, packRecordHeaderSize+packBlockHeader+packBlockEntry*((int(loc.logical)>>packBlockMinLog)+1))
	head = head[:min(len(head), packRecordHeaderSize+int(loc.stored))]
	if err := w.readAt(path, head, int64(loc.off)-packRecordHeaderSize); err != nil {'''
    b='''	headLen := packRecordHeaderSize + packBlockHeader + packBlockEntry*((int(loc.logical)>>packBlockMinLog)+1)
	headLen = min(headLen, packRecordHeaderSize+int(loc.stored))
	head, err := w.viewAt(path, int64(loc.off)-packRecordHeaderSize, headLen)
	if err != nil {'''
    change(a,b)

if 'payload' in flags:
    a='''	payload := make([]byte, p1-p0)
	if _, err := f.ReadAt(payload, int64(loc.off)+int64(p0)); err != nil {'''
    b='''	pos := int64(loc.off) + int64(p0)
	var payload []byte
	var readErr error
	if r, ok := f.(packReader); ok {
		payload, readErr = r.w.viewAt(r.path, pos, p1-p0)
	} else {
		payload = make([]byte, p1-p0)
		_, readErr = f.ReadAt(payload, pos)
	}
	if readErr != nil {
		return nil, 0, fmt.Errorf("pack: reading chunk %x: %w", sum, readErr)
	}
'''
    change(a+'''
		return nil, 0, fmt.Errorf("pack: reading chunk %x: %w", sum, err)
	}
''',b)
if {'payload','head'} & flags:
    a='// readAt reads n bytes at off of the pack file at path, through w when it is set.'
    change(a,'''// viewAt returns a read-only view of a pack window. Eviction only drops
// references, so a synchronous decoder may continue to read the view.
func (w *packWindows) viewAt(path string, off int64, n int) ([]byte, error) {
	if w != nil {
		return w.get(path, off, int64(n))
	}
	b := make([]byte, n)
	if err := w.readAt(path, b, off); err != nil {
		return nil, err
	}
	return b, nil
}

'''+a)
if 'lzrc' in flags:
    a='	case b.coder == packCoderLZRC && dict.wins != nil && len(dst) <= 1<<nativeBlockLog:'
    change(a,'''	case b.coder == packCoderLZRC && len(dict.data) == 0:
		// With no prefix, dst is already the complete history window.
		var m lzrcModel
		if dict.model != nil {
			m = *dict.model
		} else {
			m.reset()
		}
		if err := lzrcDecode(dst, 0, p, &m); err != nil {
			return fmt.Errorf("block %d: %w", i, err)
		}
'''+a)
    change('b.lens[i]&packBlockRaw == 0 && d.wins == nil {','b.lens[i]&packBlockRaw == 0 && d.wins == nil && len(d.data) != 0 {')
    change('''		wp, _ := lzrcWindows.Get().(*[]byte)
		if wp == nil {
			wp = new([]byte)
		}
''','''		var wp *[]byte
		if d.wins == nil && len(d.data) != 0 {
			wp, _ = lzrcWindows.Get().(*[]byte)
			if wp == nil {
				wp = new([]byte)
			}
		}
''')
    change('if d.wins == nil { // a pooled dictionary window needs no scratch window','if wp != nil {')
    change('''		lzrcWindows.Put(wp)
''','''		if wp != nil {
			lzrcWindows.Put(wp)
		}
''')
if 'table' in flags:
    a='func parsePackBlocksCodec(codec byte, stored []byte, storedLen int, logical uint32) (packBlocks, error) {'
    change(a,a+'''
	return parsePackBlocksScratch(codec, stored, storedLen, logical, nil)
}

// A common small span table can use caller-owned scratch instead of three heap slices.
type packSpanTable struct {
	lens [16]uint32
	sums [16][32]byte
	offs [16]int
}

func parsePackBlocksScratch(codec byte, stored []byte, storedLen int, logical uint32, scratch *packSpanTable) (packBlocks, error) {''')
    a='	b.lens, b.sums, b.offs = make([]uint32, n), make([][32]byte, n), make([]int, n)'
    change(a,'''	if scratch != nil && n <= len(scratch.lens) {
		b.lens, b.sums, b.offs = scratch.lens[:n], scratch.sums[:n], scratch.offs[:n]
	} else {
'''+a+'''
	}''')
    a='	b, err := parsePackBlocksCodec(loc.codec, head[packRecordHeaderSize:], int(loc.stored), loc.logical)'
    change(a,'''	var table packSpanTable
	b, err := parsePackBlocksScratch(loc.codec, head[packRecordHeaderSize:], int(loc.stored), loc.logical, &table)''')
Path(sys.argv[2]).write_text(s)
