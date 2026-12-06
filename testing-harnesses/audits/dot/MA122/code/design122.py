#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lanes=set(sys.argv[3].split(','))
def swap_(s,a,b):
    assert s.count(a)==1,(a,s.count(a))
    return s.replace(a,b)
if 'split' in lanes:
    s=swap_(s,'pbuf         packCompressorBuf','pbuf         packCompressorBuf\n\tblockOut     packCompressorBuf')
a=s.index('func (c *packCompressor) encodeBlocked(')
b=s.index('// trainPackDict',a)
g=s[a:b]
if 'split' in lanes:
    b0=g.index('// lzrcWorthTrying')
    h=g[:b0].replace('c.out','c.blockOut')
    h=swap_(h,'var dict []byte','// Blocked output can share bbuf, never the independent DEFLATE output.\n\tdefer func() { c.blockOut.b = nil }()\n\tvar dict []byte')
    g=h+g[b0:]
if 'budget' in lanes:
    g=swap_(g,'var dict []byte\n\tvar dsha','''limit := len(data) - max(1, len(data)/16)
	tbl := packBlockHeader + n*packBlockEntry
	if tbl > limit-n {
		return nil, false
	}
	var dict []byte
	var dsha''')
    g=swap_(g,'''limit := len(data) - max(1, len(data)/16)
	out := slices.Grow(c.bbuf[:0], packBlockHeader+n*packBlockEntry+len(data))[:packBlockHeader+n*packBlockEntry]''','''out := slices.Grow(c.bbuf[:0], tbl+len(data))[:tbl]''')
    g=swap_(g,'if tbl >= limit {','if tbl > limit-n {')
    out='c.blockOut' if 'split' in lanes else 'c.out'
    g=swap_(g,f'{out}.b, {out}.limit = out, start+len(blk)-1',
        f'{out}.b, {out}.limit = out, min(start+len(blk)-1, limit-(n-i-1))')
    g=swap_(g,'''if err != nil {
			out = append(''','''if err != nil {
			if len(blk) > limit-start-(n-i-1) {
				c.bbuf = out
				return nil, false
			}
			out = append(''')
    g=swap_(g,'out, ok = c.lz.encodeBlock(out, blk, len(blk)-1)','out, ok = c.lz.encodeBlock(out, blk, min(len(blk)-1, limit-start-(n-i-1)))')
    g=swap_(g,'''if ok {
			l = uint32(len(out) - start)
		} else {
			out = append''','''if ok {
			l = uint32(len(out) - start)
		} else {
			if len(blk) > limit-start-(n-i-1) {
				c.bbuf = out
				return nil, false
			}
			out = append''')
    assert g.count('if len(out) > limit {')==2
    g=g.replace('if len(out) > limit {','if len(out) > limit-(n-i-1) {')
if 'lazy' in lanes or 'forecast' in lanes:
    if 'budget' not in lanes:
        g=swap_(g,'out := slices.Grow(c.bbuf[:0], packBlockHeader+n*packBlockEntry+len(data))[:packBlockHeader+n*packBlockEntry]',
            'tbl := packBlockHeader + n*packBlockEntry\n\tout := slices.Grow(c.bbuf[:0], tbl+len(data))[:tbl]')
    assert g.count('slices.Grow(c.bbuf[:0], tbl+len(data))[:tbl]')==2
    g=g.replace('slices.Grow(c.bbuf[:0], tbl+len(data))[:tbl]','slices.Grow(c.bbuf[:0], tbl+min(len(data), 2*bs))[:tbl]')
    if 'forecast' in lanes:
        a0='start := len(out)\n'
        assert g.count(a0)==2
        g=g.replace(a0,'''if i == 2 && startForecast122(len(out)-tbl, n, limit-tbl) > cap(out)-tbl {
			out = slices.Grow(out, tbl+startForecast122(len(out)-tbl, n, limit-tbl)-len(out))
		}
		start := len(out)
''')
        g+='''// startForecast122 reserves from the first two observed stored blocks. The
// final rule remains authoritative; a later change in mix may still grow.
func startForecast122(firstTwo, blocks, capBytes int) int {
	return int(min(int64(capBytes), (int64(firstTwo)*int64(blocks)+1)/2))
}

'''
if 'hashlate' in lanes:
    x='''sum := sha256.Sum256(blk)
		copy(e[4:36], sum[:])
		if '''
    assert g.count(x)==2
    g=g.replace(x,'if ')
    x='''		}
	}
	c.bbuf = out
	return out, true'''
    assert g.count(x)==2
    g=g.replace(x,'''		}
	}
	for i := range n {
		sum := sha256.Sum256(data[i*bs : min(len(data), (i+1)*bs)])
		e := out[packBlockHeader+i*packBlockEntry:]
		copy(e[4:36], sum[:])
	}
	c.bbuf = out
	return out, true''')
s=s[:a]+g+s[b:]
Path(sys.argv[2]).write_text(s)
