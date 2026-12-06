#!/usr/bin/env python3
"""First arm: share disposable packed bytes only, leave loose read exactly as-is."""
from pathlib import Path
import re
import sys
s=Path(sys.argv[1]).read_text()
assert "type packProofScratch struct" in s
needle="func (s *Store) casReadH(sum [32]byte, skip map[int32]bool, h *packHandles) ([]byte, error) {"
assert s.count(needle)==1
s=s.replace(needle,needle+'''
    return s.casReadInternal(sum,skip,h,false)
}

func (s *Store) casProofH(sum [32]byte, skip map[int32]bool, h *packHandles) error {
    _,err:=s.casReadInternal(sum,skip,h,true)
    return err
}

func (s *Store) casReadInternal(sum [32]byte, skip map[int32]bool, h *packHandles, discard bool) ([]byte,error) {
''')
a=s.index("func (s *Store) casReadInternal"); b=s.index("// casReadSpan",a)
x=s[a:b]
needle="data, err := st.readPackedT(sum, loc, h, s.packTrace)"
assert x.count(needle)==1
x=x.replace(needle,'''var proof *packProofScratch
            if discard && h!=nil && loc.logical<=packProofScratchLimit {
                if h.proof==nil {h.proof=&packProofScratch{}}
                proof=h.proof
            }
            data, err := st.readPackedRecord(sum,loc,h,s.packTrace,false,proof)''')
s=s[:a]+x+s[b:]
s,n=re.subn(r"_, (r?err) := s\.casReadH\((sum, nil|c\.sum, carry\.skip), h\)",r"\1 := s.casProofH(\2, h)",s)
assert n==3, n
s,n=re.subn(r"_, (err|needErr\[i\]) = s\.casReadH\(((?:req\[i\]|c)\.sum), skip, h\)",r"\1 = s.casProofH(\2, skip, h)",s)
assert n==2,n
Path(sys.argv[2]).write_text(s)
