from pathlib import Path
import sys
src,dst,helper=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index("func (s *Store) ingestStream")
b=s.index("\nfunc ",a+1)
t=s[a:b]
old="overlapped := false"
assert t.count(old)==1
t=t.replace(old,"var ma3303Memo repeatDigestMemo\n\t"+old)
old='''} else {
\t\t\t\tsum = sha256.Sum256(chunk)
\t\t\t}'''
assert t.count(old)==1
t=t.replace(old,'''} else if ma3303Trial.Load(){
                sum=ma3303Memo.sum(chunk)
            } else {
                sum=sha256.Sum256(chunk)
            }''')
h=helper.read_text()
assert h.startswith("package main\n")
h=h[h.index("type repeatDigestMemo"):]
dst.write_text(s[:a]+t+s[b:]+"\nvar ma3303Trial atomic.Bool\n"+h)
