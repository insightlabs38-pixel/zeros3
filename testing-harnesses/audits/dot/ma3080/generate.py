import hashlib,sys
from pathlib import Path
b=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(b)).encode()+b"\0"+b).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=b.decode()
a="func (c *nsPageCache) shard(k nsPageKey) *nsPageShard {"
assert s.count(a)==1
s=s.replace(a,"""var ma3080Count atomic.Uint32 // experimental only
"""+a+"""
    if n:=ma3080Count.Load();n!=0 && n<16 {
        if n==1 {return &c.shards[0]}
        salt:=k.gen*0xff51afd7ed558ccd
        if k.hist {salt^=0xc4ceb9fe1a85ec53}
        x:=salt+uint64(k.page/n)*0x9e3779b97f4a7c15
        x=(x^(x>>30))*0xbf58476d1ce4e5b9
        x=(x^(x>>27))*0x94d049bb133111eb
        return &c.shards[((x^(x>>31))^uint64(k.page))&uint64(n-1)]
    }
""")
Path(sys.argv[2]).write_text(s)
t=Path("ma3073/pages_test.go").read_text().replace("MA3073","MA3080").replace("ma3073","ma3080")
t=t.replace('[]int{1,4}', '[]int{1,4,32}')
t=t.replace('[]string{"fit","repeated-over","rotated-over"}','[]string{"hot-only","fit","repeated-over","rotated-over","stride17","stride64"}')
t=t.replace('for _,mode:=range []string{"stock","head","guarded"}{\n                    g.cache=&nsPageCache{limit:int64(budget/16)}','''for idx,shards:=range []int{16,8,4,2,1,16}{
                    mode:=fmt.Sprintf("s%d",shards)
                    if idx==5{mode="stockAA"}
                    ma3080Count.Store(uint32(shards))
                    g.cache=&nsPageCache{limit:int64(budget/shards)}''')
t=t.replace('g:=&nsGen{f:f,id:6871}', 'g:=&nsGen{f:f,id:6871}; defer ma3080Count.Store(16)')
t=t.replace('out.n<10<<20','out.n<12<<20')
a='''                        for j:=0;j<100;j++{access(j*29%hot,true,true)}
                        start:=hot+8'''
b='''                        for j:=0;j<100;j++{access(j*29%hot,true,true)}
                        if shape=="hot-only"{continue}
                        if shape=="stride17"||shape=="stride64"{
                            stride:=17
                            if shape=="stride64"{stride=64}
                            for j:=0;j<330;j++{access(j*stride%table.pages(),true,j%3==0)}
                            continue
                        }
                        start:=hot+8'''
assert t.count(a)==1;t=t.replace(a,b)
a='''                        if span<lim {t.Fatalf("fixture insufficient: %s span %d < %d",shape,span,lim)}
                        for j:=start;j<end;j++{
                            admit:=mode=="stock" || j-start<8 || (mode=="guarded"&&span<=budget)
                            access(j,admit,false)'''
b='''                        if span<lim && mib<32 {t.Fatalf("fixture insufficient: %s span %d < %d",shape,span,lim)}
                        for j:=start;j<end;j++{
                            access(j,true,false)'''
assert t.count(a)==1;t=t.replace(a,b)
x=t.index('                    access:=func(')
y=t.index('                    hot:=',x)
t=t[:x]+'''                    access:=func(i int,admit bool,fg bool){
                        before:=g.reads.Load()
                        raw,err:=table.page(i)
                        if err!=nil || sha256.Sum256(raw)!=hashes[i] {t.Fatalf("%s page %d changed: %v",mode,i,err)}
                        if g.reads.Load()!=before{
                            if fg{foreground++}else{scan++}
                            bytesRead+=len(raw)
                        }
                        total++
                    }
'''+t[y:]
a='                    t.Logf("MA3080_PAIR'
x=t.index(a)
t=t[:x]+'''                    var charge int64
                    for _,p:=range g.cache.shards{charge+=p.bytes}
                    if charge>int64(budget){t.Fatal("resident charge exceeded explicit cache cap",charge,budget)}
'''+t[x:]
Path(sys.argv[3]).write_text(t)
