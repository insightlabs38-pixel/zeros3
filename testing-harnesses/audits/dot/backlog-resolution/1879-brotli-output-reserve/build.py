from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();a=s.index('func hcBrotliz3_decode(');b=s.index('\n}',a)+2;old=s[a:b]
f=old
needle='\t\t\tr.alignByte()\n\t\t\tfor i := 0; i < mlen && !r.bad; i++ {'
assert f.count(needle)==1
f=f.replace(needle,'\t\t\tr.alignByte()\n            if bstart==0 && !r.bad && hcBrotliz3_reserveFirst(mlen,len(src)) {out=make([]byte,0,mlen)}\n\t\t\tfor i := 0; i < mlen && !r.bad; i++ {')
needle='\t\tend := len(out) + mlen'
assert f.count(needle)==1
f=f.replace(needle,'        if bstart==0 && !r.bad && hcBrotliz3_reserveFirst(mlen,len(src)) {out=make([]byte,0,mlen)}\n'+needle)
helper='''// First-block capacity is only an allocation hint after the existing
// decoded-size bound and block framing have passed. Bound the larger upfront
// reservation by resident input size; short highly compressed input retains
// the ordinary incremental growth. No decode limit or acceptance changes.
func hcBrotliz3_reserveFirst(mlen,srcLen int) bool {
 return mlen <=64<<10 || mlen<=1<<20 && srcLen >= (mlen+3)/4
}

'''
Path(sys.argv[2]).write_text(s[:a]+helper+f+s[b:])
Path(sys.argv[3]).write_text('package main\n'+old.replace('func hcBrotliz3_decode(', 'func stockBrotliDecode1879('))
