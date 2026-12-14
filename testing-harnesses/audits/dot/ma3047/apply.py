#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
a=s.index("func xdFramePayload(")
b=s.index("// xdLZRCRecode",a)
frame=s[a:b]
helper='''var ma3047Cutoff, ma3047Reserve bool

type ma3047CutoffWriter struct {
 buf bytes.Buffer
 limit int
}

func (w *ma3047CutoffWriter) Write(p []byte)(int,error) {
 if len(p)>=w.limit-w.buf.Len() {return 0,errDelta}
 return w.buf.Write(p)
}

func ma3047Deflate(b []byte, level, limit int)([]byte,bool){
 if !ma3047Cutoff {
  z:=xdDeflate(b,level)
  return z,len(z)<limit
 }
 if limit<=0{return nil,false}
 cw:=ma3047CutoffWriter{limit:limit}
 w:=xdFlateGet(level,&cw)
 _,err:=w.Write(b)
 if err==nil {err=w.Close()}
 xdFlatePut(level,w)
 if err!=nil{return nil,false}
 return cw.buf.Bytes(),true
}

'''
for term,limit in (("f.prog","best"),("p.prog","best"),("rp","best"),("p","best")):
 x=f"if z := xdDeflate({term}, 6); len(z) < len({limit}) {{"
 assert frame.count(x)==1,x
 frame=frame.replace(x,f"if z, ok := ma3047Deflate({term}, 6, len({limit})); ok {{",1)
s=s[:a]+helper+frame+s[b:]
a=s.index("func xdEncodeFramed(");b=s.index("// xdRecode ",a)
enc=s[a:b]
old='''	for _, p := range payloads {
		h = append(h, p...)
	}'''
new='''	if ma3047Reserve {
		var extra int
		for _, p := range payloads {
			if len(p)>int(^uint(0)>>1)-len(h)-extra {return nil,nil,nil,errDelta}
			extra += len(p)
		}
		h = slices.Grow(h,extra)
	}
	for _, p := range payloads {
		h = append(h, p...)
	}'''
assert enc.count(old)==1
s=s[:a]+enc.replace(old,new,1)+s[b:]
dst.write_text(s)
