from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdDecodeFrameWith(');b=s.index('// xdLZRCDecode',a)
r=s[a:b]
q='prog := payload'
assert r.count(q)==1
r=r.replace(q,q+'\n var ma2074Prefix int64')
q='prog, err = xdLZRCDecode(payload, d, limit)'
assert r.count(q)==1
r=r.replace(q,q+'\n ma2074Prefix=int64(len(d))')
q='return ops, nil'
assert r.count(q)==1
r=r.replace(q,'''if ma2074Count.Load(){
  stat:=&ma2074Raw[ma2074Codec(f.mode)]
  stat[0].Add(1)
  stat[1].Add(xdFrameBytes(f,ops))
  var owns bool
  for _,op:=range ops{
    if len(op.lit)>0||len(op.res)>0{owns=true;break}
  }
  held:=int64(cap(ops))*80
  if owns {held+=int64(cap(prog))+ma2074Prefix;stat[3].Add(ma2074Prefix);stat[4].Add(1)}
  stat[2].Add(held)
 }
 return ops, nil''')
s=s[:a]+'''var ma2074Count atomic.Bool
var ma2074Raw [3][6]atomic.Int64

func ma2074Codec(mode byte) int{
 if mode&xdModeLZRC!=0{return 2}
 if mode&xdModeDeflate!=0{return 1}
 return 0
}

'''+r+s[b:]
a=s.index('func (d *authDeltaBody) retainFrame(');b=s.index('\n}',a)
r=s[a:b]
q='f := d.hdr.frames[i]'
assert r.count(q)==1
r=r.replace(q,q+'\n if ma2074Count.Load(){ma2074Raw[ma2074Codec(f.mode)][5].Add(1)}')
p.write_text(s[:a]+r+s[b:])
