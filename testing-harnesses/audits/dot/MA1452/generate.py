from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a=t.index('func chooseSmallRecordContext(')
b=t.index('\nfunc choosePackPreset',a)
stock=t[a:b]
v=stock.replace('chooseSmallRecordContext','ma1452SuffixContext',1)
i=v.index('\n\tcopied := ')
v=v[:i]+'''
    plains := sample(held,smallContextPrice)
    if len(plains)==0{return nil}
    normal:=make([]int,len(plains))
    for i,p:=range plains{o,_:=comp.encodeIndependent(p);normal[i]=len(o)}
    old:=comp.blk
    defer func(){comp.blk=old}()
    var best *packDict
    var bestNet int64
    last:=0
    for _,width:=range []int{4096,8192,12288,smallContextBytes}{
        k:=min(width,len(data))
        if k==last {continue}
        last=k
        d0:=data[len(data)-k:]
        copied:=append([]byte(packDictCopyMagic),d0...)
        d:=&packDict{sha:sha256.Sum256(d0),copySHA:sha256.Sum256(copied),data:d0}
        if slices.ContainsFunc(batch, func(c compactCandidate)bool{return c.sum==d.sha||c.sum==d.copySHA}){continue}
        cost:=int64(len(d0)+len(copied)+2*packRecordBytes)
        comp.blk=d
        saved:=0
        for i,p:=range plains{
            if c:=comp.encodePreset(p,normal[i]);c!=nil{saved+=normal[i]-len(c)}
        }
        gross:=int64(saved)*int64(len(small))
        spend:=cost*int64(len(plains))
        if gross*4<=5*spend {continue}
        if net:=gross-spend;net>bestNet{best,bestNet=d,net}
    }
    return best
}
'''
s=stock.replace(') *packDict {',') *packDict {\n if ma1452Suffix {return ma1452SuffixContext(batch,read,comp)}',1)
t=t[:a]+'var ma1452Suffix bool\n\n'+s+'\n'+v+t[b:]
(p/'src/zeros3.go').write_text(t)
(p/'suffix-policy-experiment.patch').write_text(''.join(__import__('difflib').unified_diff(s.replace(' if ma1452Suffix {return ma1452SuffixContext(batch,read,comp)}\n','').splitlines(True),(s+'\n'+v).splitlines(True),fromfile='a/test-selector.go',tofile='b/test-selector.go')))
