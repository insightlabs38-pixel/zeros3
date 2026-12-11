from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='func packDictCopy(path string, sha [32]byte)'
i=t.index(a);j=t.index('\n// fileDictFunc',i)
f=t[i:j]
x='''entries, _, err := readPackLayout(f, size)'''
assert f.count(x)==1
f=f.replace(x,'''var index,body io.ReaderAt=f,f
 if lr505DictRead!=nil {
    index=lr505MeasuredRead{f,0}
    body=lr505MeasuredRead{f,1}
 }
 entries,_,err:=readPackLayout(index,size)''')
f=f.replace('return fileDictFunc(f, entries)(sha)','return fileDictFunc(body,entries)(sha)')
inst='''
var lr505DictRead func(int,int)
type lr505MeasuredRead struct{r io.ReaderAt;part int}
func(m lr505MeasuredRead)ReadAt(p []byte,at int64)(int,error){
 n,e:=m.r.ReadAt(p,at)
 if lr505DictRead!=nil{lr505DictRead(m.part,n)}
 return n,e
}

'''
t=t[:i]+inst+f+t[j:]
x='func parseServedManifest(data []byte, id string, sha [32]byte) (*servedManifest, error) {'
assert t.count(x)==1
t=t.replace(x,'var lr505ParsedManifest func()\n\n'+x+'\n if lr505ParsedManifest!=nil{lr505ParsedManifest()}')
(p/'src/zeros3.go').write_text(t)
