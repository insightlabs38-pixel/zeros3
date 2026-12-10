from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('// BuildWIndex indexes base with')
b=s.index('func dwDcore_readFull',a)
old=s[a:b]
clean=s[:a]+(p/'replacement.txt').read_text()+'\n'+s[b:]
(p/'src'/'zeros3.go').write_text(clean)
(p/'src'/'ma1038_stock_test.go').write_text('package main\nimport ("io";"sync";"sync/atomic";"crypto/sha256")\n'+old.replace('dwDcoreBuildWIndex(','ma1038Stock(',1))
r=(p.parent/'ma1037/receipt_test.go').read_text()
r=r.replace('ma1037','ma1038').replace('MA1037','MA1038')
r=r.replace('dwDcoreBuildWIndex(','ma1038Stock(')
r=r.replace('[]int{0,1,2,3}','[]int{3}').replace('[]int{0,1}','[]int{1}')
r=r.replace('[]int{-1,0,1,3,-1}','[]int{-1,3,-1}')
import re
r=re.sub(r'ma1038Build\(([^\n]+?),(mode|m)\)',r'dwDcoreBuildWIndex(\1)',r)
r=r.replace('for _,mode:=range []int{1} {','for range 1 {')
r=r.replace('48<<20','96<<20').replace('26<<20','53<<20')
r=r.replace('"git.tar.gz",4<<20','"git.tar.gz",4<<20') # exact corpus reference below
(p/'src'/'ma1038_test.go').write_text(r)
