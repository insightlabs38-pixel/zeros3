from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func xdFramePayload(');j=s.index('// xdLZRCRecode is',i)
v=s[i:j]
assert v.count('; len(z) < len(best) {')==4
v=v.replace('xdDeflate(f.prog, 6)','ma2052Deflated(f.prog,nil,len(best),1)')
v=v.replace('xdDeflate(p.prog, 6)','ma2052Deflated(p.prog,nil,len(best),1)')
v=v.replace('xdDeflate(rp, 6)','ma2052Deflated(rp,nil,len(best),1)')
v=v.replace('xdDeflate(p, 6)','ma2052Deflated(p,nil,len(best),1)')
v=v.replace('; len(z) < len(best) {','; len(z)>0 && len(z) < len(best) {')
v=v.replace('desc := xdDictDesc(segs)','desc := xdDictDesc(segs)\n if ma2052Mode.Load()&2!=0 && len(desc)>=len(best){continue}')
v=v.replace('z := xdDeflateDict(progs[k].prog, dict)','z := ma2052Deflated(progs[k].prog,dict,len(best)-len(desc),2)')
v=v.replace('if len(desc)+len(z) < len(best) {','if len(z)>0 && len(desc)+len(z) < len(best) {')
i0=s.index('// xdFramePayload picks',0,i)
extra="""var ma2052Mode atomic.Int64
var ma2052Limit = errors.New("candidate no longer smaller")

type ma2052Buffer struct{
 b []byte
 limit int
}
func(w *ma2052Buffer)Write(p []byte)(int,error){
 if len(p)>=w.limit-len(w.b){return 0,ma2052Limit}
 w.b=append(w.b,p...)
 return len(p),nil
}

func ma2052Deflated(in,dict []byte,limit int,which int64)[]byte{
 if ma2052Mode.Load()&which==0{
  if which==2{return xdDeflateDict(in,dict)}
  return xdDeflate(in,6)
 }
 if limit<=0{return nil}
 dst:=&ma2052Buffer{limit:limit}
 var w *flate.Writer
 if which==2{w,_=flate.NewWriterDict(dst,6,dict)}else{w=xdFlateGet(6,dst)}
 _,err:=w.Write(in)
 if err==nil{err=w.Close()}
 if which!=2{xdFlatePut(6,w)}
 if err!=nil{return nil}
 return dst.b
}

"""
p.write_text(s[:i0]+extra+s[i0:i]+v+s[j:])
