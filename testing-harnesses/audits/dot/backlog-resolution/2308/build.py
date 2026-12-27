from pathlib import Path
import sys,re
s=Path(sys.argv[1]).read_text()
a='''func (w *repDFWindow) Copy(d, length int) {
\tfor i := 0; i < length; i++ {'''
b='''func (w *repDFWindow) Copy(d, length int) {
    // A logically nonoverlapping, physically contiguous match is an
    // ordinary memmove even if the ring's physical spans overlap.
    if length>=12 && d>=length {
        to,from:=int(w.n&w.mask),int((w.n-int64(d))&w.mask)
        if to+length<=len(w.buf)&&from+length<=len(w.buf){
            copy(w.buf[to:to+length],w.buf[from:from+length])
            w.n+=int64(length);return
        }
    }
\tfor i := 0; i < length; i++ {'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
def fn(name):
 idx=s.index('func '+name)
 end=s.index('\n// Port source:',idx)
 return s[idx:end].rstrip()+'\n'
old=fn('repDFStreamParse(').replace('repDFStreamParse(','stockStreamParse2308(',1).replace('repDFstreamTokens(','stockStreamTokens2308(')
tok=fn('repDFstreamTokens(').replace('repDFstreamTokens(','stockStreamTokens2308(',1).replace('win.Copy(d, t.Length())','stockCopy2308(win,d,t.Length())')
copy=fn('(w *repDFWindow) Copy(').replace('(w *repDFWindow) Copy(d, length int)','stockCopy2308(w *repDFWindow,d, length int)')
assert 'stockCopy2308' in tok
Path(sys.argv[3]).write_text('package main\nimport ("io";"fmt")\n'+old+tok+copy)
