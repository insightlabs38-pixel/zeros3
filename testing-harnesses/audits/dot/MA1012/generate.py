from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func bitPatchRead(');b=s.index('// Range materialization only reads',a);r=s[a:b]
def edit(old,new):
 global r
 assert r.count(old)==1,old
 r=r.replace(old,new)
edit('p, err := parseBitPatchLayout(c.Rep)','''mode:=ma1012Mode.Load()
    var p bitPatchLayout
    var err error
    useCache:=mode&2!=0&&c.env.Cache!=nil&&c.ID!=([32]byte{})&&len(c.Rep.Members)>128
    if useCache{p,_=c.env.Cache.getDerived(c.ID).(bitPatchLayout)}
    if p.sourceEnd==nil{
     ma1012Layouts.Add(1)
     p,err=parseBitPatchLayout(c.Rep)
     if err==nil&&useCache{c.env.Cache.putDerived(c.ID,p,int64(cap(p.sourceEnd))*8+128)}
    }''')
edit('cache := make([][]byte, sourceCount)','var cache [][]byte\n if mode&1==0{cache=make([][]byte,sourceCount)}')
edit('load := func(at, need int) ([]byte, error) {','''load := func(at, need int) ([]byte,error){
        if cache==nil{cache=make([][]byte,sourceCount)}''')
edit('cache[i] = loaded','cache[i]=loaded\n ma1012Loads.Add(m.Size)')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
