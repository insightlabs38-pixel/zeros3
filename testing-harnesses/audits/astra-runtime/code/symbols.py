"""Extract the active scalar inflater into an isolated symbol census.
Count only the bulk decoder. Bounds for pair fusion, never a speed claim."""
from pathlib import Path
import sys
s=Path('zeros3.go').read_text()
s=s[s.index('// An inflate table entry'):s.index('// 4b2. LZRC')]
k=s.index('func infFast(')
a,s=s[:k],s[k:]
assert s.count('out[op] = byte(e >> 16)')==4
s=s.replace('out[op] = byte(e >> 16)','countLit(int(e&31));out[op] = byte(e >> 16)')
s=s.replace('dist := int(d>>16)', 'countMatch(int(e&31),int(d&31),length);dist := int(d>>16)')
s=s.replace('e := lt[buf&','last=0; e := lt[buf&',1)
s=s.replace('if e&infExc != 0 {','if e&infExc != 0 {last=0;extendedLen=true;',1)
s=s.replace('if d&infExc != 0 {','if d&infExc != 0 {extendedDist=true;',1)
s=s.replace('// e is the next entry, not yet consumed.', 'extendedLen=false;extendedDist=false')
s=s.replace('func infDynamic(br *infBits, st *infState) bool {','func infDynamic(br *infBits, st *infState) bool {blocks++;')
head='''package main
import("bytes";"compress/flate";"crypto/sha256";"encoding/binary";"errors";"fmt";"math/bits";"os";"path/filepath";"runtime";"sync")
var extendedLen,extendedDist bool
var blocks,literals,matches,pairs,priorLen,last,short,shortDist,both,matchBytes int
func countLit(n int){
    literals++
    if extendedLen{last=0}else if last!=0 && last+n<=infLitBits{pairs++;last=0}else{last=n}
}
func countMatch(n,d,k int){
    matches++; matchBytes+=k
    if last!=0 && last+n<=infLitBits{priorLen++}
    if !extendedLen && !extendedDist && n+d<=infLitBits{both++}
    if !extendedDist && d<=infDistBits{shortDist++}
    if k<=16{short++}
    last=0
}
'''
tail='''
func measure(name string,b []byte,level,chunk int){
    blocks,literals,matches,pairs,priorLen,last,short,shortDist,both,matchBytes=0,0,0,0,0,0,0,0,0,0
    stored:=0
    w,err:=flate.NewWriter(nil,level);if err!=nil{panic(err)}
    for i:=0;i<len(b);i+=chunk{
        var dst bytes.Buffer
        src:=b[i:min(i+chunk,len(b))]
        w.Reset(&dst)
        if _,err:=w.Write(src);err!=nil{panic(err)}
        if err:=w.Close();err!=nil{panic(err)}
        out:=make([]byte,len(src))
        if err:=inflateExact(out,dst.Bytes(),nil);err!=nil||!bytes.Equal(src,out){panic("census mismatch")}
        stored+=dst.Len()
    }
    fmt.Printf("name=%s sha=%x size=%d level=%d block=%d stored=%d dynamic=%d lit=%d match=%d matchBytes=%d litPair11=%d litLen11=%d lenDist11=%d dist8=%d match16=%d\\n",name,sha256.Sum256(b),len(b),level,chunk,stored,blocks,literals,matches,matchBytes,pairs,priorLen,both,shortDist,short)
}
func main(){
    for _,file:=range []string{"bin/go","pkg/tool/linux_amd64/compile","pkg/tool/linux_amd64/link","zeros3.go"}{
        name:=file
        if file!="zeros3.go"{name=filepath.Join(runtime.GOROOT(),file)}
        b,e:=os.ReadFile(name);if e!=nil{panic(e)}
        measure(file,b,1,4<<20)
        measure(file,b,6,64<<10)
    }
}
'''
Path(sys.argv[1]).write_text(head+a+s+tail)
