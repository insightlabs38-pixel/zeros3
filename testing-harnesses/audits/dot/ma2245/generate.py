from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func authSketchAt(');z=s.index('\n// authSrcCalls',a);q=s[a:z]
needle='func authSketchAt(r io.ReaderAt, size int64, k int) ([]uint64, error) {'
assert q.count(needle)==1
q=q.replace(needle,needle+'''
 if ma2245Direct.Load(){ return ma2245SketchAt(r,size,k) }
''')
q+='''
var ma2245Direct atomic.Bool
var ma2245SketchBufs=sync.Pool{New:func()any{b:=make([]byte,(1<<20)+xdWindow-1);return &b}}

func (a *authSketch) addFullWindows(w []byte){
 if len(w)<xdWindow{return}
 h:=xdWindowHash(w[:xdWindow])
 a.add(xdMix(h))
 for i,c:=range w[xdWindow:]{
  h=(h-(uint64(w[i])+1)*xdPow)*xdP+uint64(c)+1
  a.add(xdMix(h))
 }
}

func ma2245SketchAt(r io.ReaderAt,size int64,k int)([]uint64,error){
 sk:=authSketch{k:k};tail:=0
 pb:=ma2245SketchBufs.Get().(*[]byte)
 defer ma2245SketchBufs.Put(pb)
 buf:=*pb
 for off:=int64(0);off<size;{
  n,err:=r.ReadAt(buf[tail:tail+int(min(1<<20,size-off))],off)
  if n==0&&err!=nil{return nil,err}
  w:=buf[:tail+n]
  sk.addFullWindows(w)
  off+=int64(n)
  tail=min(xdWindow-1,len(w))
  copy(buf,w[len(w)-tail:])
 }
 return sk.out,nil
}
'''
s=s[:a]+q+s[z:]
a=s.index('func (p rsParams) sketchFeaturesAt(');z=s.index('\n// rsPost',a);q=s[a:z]
x=q.index('\n\t\tfor _, c := range buf[tail : tail+m] {');y=q.index('\n\t\tw := buf[:tail+m]',x)
old=q[x:y]; q=q[:x]+'''
        if ma2245Direct.Load(){
            sk.addFullWindows(buf[tail-min(tail,xdWindow-1):tail+m])
        }else{'''+old+'''
        }'''+q[y:]
p.write_text(s[:a]+q+s[z:])
