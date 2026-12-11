from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1452/src/zeros3.go').read_text()
t=t.replace('var ma1452Suffix bool','var ma1454Policy int')
t=t.replace('if ma1452Suffix {return ma1452SuffixContext(batch,read,comp)}','if ma1454Policy!=0 {return ma1454PolicyContext(batch,read,comp)}')
t=t.replace('func ma1452SuffixContext(', 'func ma1454PolicyContext(')
a=t.index('func ma1454PolicyContext(')
b=t.index('\nfunc choosePackPreset',a)
s=t[a:b]
s=s.replace('small := make([]compactCandidate, 0, len(batch))','small := make([]compactCandidate, 0, len(batch))\n var rawBytes int64',1)
s=s.replace('small = append(small, c)','small = append(small,c)\n rawBytes+=c.size',1)
x='for _,width:=range []int{4096,8192,12288,smallContextBytes}{'
assert s.count(x)==1
s=s.replace(x, '''var widths []int
    switch ma1454Policy{
    case 1:
       width:=smallContextBytes
       if len(small)<=128{width=4096}else if len(small)<=384{width=8192}
       widths=[]int{width}
    case 2:
       width:=smallContextBytes
       if rawBytes<=96<<10{width=4096}else if rawBytes<=256<<10{width=8192}
       widths=[]int{width}
    case 3:
       widths=[]int{smallContextBytes}
       if len(small)<=256{
         w:=8192
         if len(small)<=128{w=4096}
         widths=append(widths,w)
       }
    }
    for i,width:=range widths{''')
x='if net:=gross-spend;net>bestNet{best,bestNet=d,net}'
assert s.count(x)==1
s=s.replace(x,x+'\n if ma1454Policy==3&&i==0{return best}')
t=t[:a]+s+t[b:]
(p/'src/zeros3.go').write_text(t)
s=(p.parent/'ma1452/src/ma1452_test.go').read_text().replace('1452','1454').replace('SuffixWholePacks','SingleSuffixWholePacks')
s=s.replace('ma1454Suffix = false','ma1454Policy=0').replace('ma1454Suffix = arm == 1','ma1454Policy=arm')
s=s.replace('var stable [2][32]byte','var stable [4][32]byte').replace('p < 5','p < 4').replace('j < 2','j < 4').replace('(p + j) % 2','(p+j)%4')
x='{"zlib-family", "ma1171/inputs/zlib-1.4.tar.gz", "02dd159783677a749c04adbdd02b55b8a2bcc7e054f51b76b549199a916ad584"},'
assert s.count(x)==1
s=s.replace(x,x+'\n {"nginx-extra","lr464/corpus/nginx-1.26.0.tar.gz","d2e6c8439d6c6db5015d8eaab2470ab52aef85a7bf363182879977e084370497"},')
(p/'src/ma1454_test.go').write_text(s)
