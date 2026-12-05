from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='''		return s.seek.deflateWith(nil, pw, repIRBucketReplay(), lo, hi, w)'''
b='''		if os.Getenv("ZEROS3_ZIP_SEEK_AHEAD_LAB") == "coalesce" {
			s.seek.prefetchZipRange(pw, lo, hi)
		}
		return s.seek.deflateWith(nil, pw, repIRBucketReplay(), lo, hi, w)'''
assert s.count(a)==1
s=s.replace(a,b)
p=s.index('// zipAhead serves')
s=s[:p]+'''// prefetchZipRange coalesces the predicted plaintext extent of an exact range.
// This is only a hint: the reader still requests its own required extents, and
// a failed prefetch falls back to them. Whole verification does not use it.
func (z *gzSeek) prefetchZipRange(pw *repPlainWin, lo, hi int64) {
	first := sort.Search(len(z.bits), func(i int) bool { return z.bits[i]/8 >= lo }) - 1
	last := sort.Search(len(z.bits), func(i int) bool { return z.bits[i] >= 8*hi }) - 1
	first = max(0, first)
	if last < first {
		return
	}
	blockStart := sort.Search(len(z.sk.Blocks), func(i int) bool { return z.btok[i+1] > z.utok[first] })
	blockEnd := sort.Search(len(z.sk.Blocks), func(i int) bool { return z.btok[i+1] >= z.utok[last]+z.sk.Units[last].NTokens })
	for k := blockStart; k <= min(blockEnd, len(z.sk.Blocks)-1); k++ {
		if z.sk.Blocks[k].Pred {
			return // its regenerated Huffman header may need the rest of this block
		}
	}
	from := max(0, z.upos[first]-repIRwarmMax)
	to := z.upos[last]+int64(z.sk.Units[last].PlainLen)
	if to-from > 0 && to-from <= 1<<20 {
		if _, err := pw.at(from, to); err != nil {
			pw.buf = pw.buf[:0]
		}
	}
}

'''+s[p:]
Path(sys.argv[2]).write_text(s)
