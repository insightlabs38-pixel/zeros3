from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2245/generate.py',str(p)],check=True)
s=p.read_text().replace('ma2245','ma2248')
q='var ma2248SketchBufs=sync.Pool{New:func()any{b:=make([]byte,(1<<20)+xdWindow-1);return &b}}\n'
assert s.count(q)==1
s=s.replace(q,'')
a=s.index('func ma2248SketchAt(')
z=s.index('\n// authSrcCalls',a)
s=s[:a]+'''func ma2248SketchAt(r io.ReaderAt,size int64,k int)([]uint64,error){
 sk:=authSketch{k:k}
 var bridge [2*(xdWindow-1)]byte
 tail:=0
 pb:=authSketchBufs.Get().(*[]byte)
 defer authSketchBufs.Put(pb)
 buf:=*pb
 for off:=int64(0);off<size;{
  n,err:=r.ReadAt(buf[:min(int64(len(buf)),size-off)],off)
  if n==0&&err!=nil{return nil,err}
  // Neither side of bridge can contain an entire window by itself.
  // Adding these windows, then the contiguous current windows, preserves
  // their exact order, including with small reads.
  joined:=tail+copy(bridge[tail:],buf[:min(n,xdWindow-1)])
  sk.addFullWindows(bridge[:joined])
  sk.addFullWindows(buf[:n])
  if n>=xdWindow-1{
   tail=xdWindow-1
   copy(bridge[:tail],buf[n-tail:n])
  }else{
   tail=min(xdWindow-1,joined)
   copy(bridge[:tail],bridge[joined-tail:joined])
  }
  off+=int64(n)
 }
 return sk.out,nil
}
'''+s[z:]
p.write_text(s)
