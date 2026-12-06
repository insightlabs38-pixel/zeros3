#!/usr/bin/env python3
"""Direct digit-pair ablation and optional materialized columns, same frozen bytes."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace("previous           int64","previous           int64\n plain []byte")
# gofmt alignment may vary; insert based on the type blocks, not spaces.
a=s.index("type slot89 struct");b=s.index("type shape89 struct",a)
x=s[a:b]
if "plain []byte" not in x:x=x.replace("struct {","struct {\n plain []byte",1)
s=s[:a]+x+s[b:]
a=s.index("type shape89 struct");b=s.index("type decoder89 struct",a)
s=s[:a]+s[a:b].replace("struct {","struct {\n visit int",1)+s[b:]
a=s.index("type decoder89 struct");b=s.index("const cap89",a)
s=s[:a]+s[a:b].replace("struct {","struct {\n columns bool\n digits []byte",1)+s[b:]
n=s.index("func fill89")
helpers='''var asciiPairs89=func()(t [100]uint16){
 for a:=0;a<10;a++{for b:=0;b<10;b++{t[10*a+b]=uint16('0'+a)|uint16('0'+b)<<8}}
 return
}()

func ascii89(p []byte)bool{
 for len(p)>=8{
  v:=binary.LittleEndian.Uint64(p[:8])
  if v&0xf0f0f0f0f0f0f0f0!=0x3030303030303030 ||
   ((v&0x0f0f0f0f0f0f0f0f)+0x0606060606060606)&0x1010101010101010!=0{return false}
  p=p[8:]
 }
 for _,v:=range p{if v<'0'||v>'9'{return false}}
 return true
}
func decimal89(dst []byte,v int64){
 i:=len(dst)
 for i>=2{i-=2;binary.LittleEndian.PutUint16(dst[i:i+2],asciiPairs89[v%100]);v/=100}
 if i==1{dst[0]='0'+byte(v)}
}
func bcdColumn89(p,dst []byte)bool{
 i:=0
 for ;i+1<len(dst);i+=2{
  v:=pairs89[p[i/2]];if v==0{return false}
  binary.LittleEndian.PutUint16(dst[i:i+2],v)
 }
 if i<len(dst){v:=p[i/2]>>4;if v>9{return false};dst[i]='0'+v}
 return true
}
func columns89(shapes []shape89,counts *[65]int, arena []byte)bool{
 at:=0
 for i:=range shapes{
  s:=&shapes[i]
  for j:=0;j<s.n;j++{
   c:=&s.col[j];n:=c.width*counts[i+1]
   if c.mode==0{
    if !ascii89(c.p.b){return false};c.plain=c.p.b;c.p.n=len(c.p.b);continue
   }
   if at+n>len(arena){return false}
   c.plain=arena[at:at+n:at+n];at+=n
   if c.mode==1{
    if !bcdColumn89(c.p.b,c.plain){return false}
    continue
   }
   var prev int64
   src:=c.p.b
   limit:=powers89[c.width]
   for off:=0;off<n;off+=c.width{
    u,k:=binary.Uvarint(src)
    if k<=0||u>=2_000_000_000_000_000_000{return false}
    src=src[k:]
    prev+=int64(u>>1)^(-int64(u&1))
    if prev<0||prev>=limit{return false}
    decimal89(c.plain[off:off+c.width],prev)
   }
   if len(src)!=0{return false}
   c.p.n=len(c.p.b)
  }
 }
 return true
}

'''
s=s[:n]+helpers+s[n:]
a=s.index("func fill89");b=s.index("func (d *decoder89) decode",a)
x=s[a:b]
left=x.index("for _, x := range p {");right=x.index("copy(dst, p)",left)
x=x[:left]+"if !ascii89(p){return false}\n"+x[right:]
left=x.index("for i := len(dst) - 1;");right=x.index("\n\tdefault:",left)
x=x[:left]+"decimal89(dst,n)"+x[right:]
s=s[:a]+x+s[b:]
a=s.index("func (d *decoder89) decode")
n=s.index("if cap(d.out) < n",a)
s=s[:n]+'''if d.columns {
  if cap(d.digits)<n{d.digits=make([]byte,n)}
  if !columns89(d.shapes,&counts,d.digits[:n]){return nil,errRecipe89}
 }
 '''+s[n:]
a=s.index("sh := &d.shapes[v-1]",a);b=s.index("if !put(sh.lit[sh.n])",a)
s=s[:a]+'''sh := &d.shapes[v-1]
 if d.columns {
  for j:=0;j<sh.n;j++{
   col:=&sh.col[j];at0:=sh.visit*col.width
   if at0+col.width>len(col.plain)||!put(sh.lit[j])||!put(col.plain[at0:at0+col.width]){return nil,errRecipe89}
  }
  sh.visit++
 } else{
  for j := 0; j < sh.n; j++ {
   col := &sh.col[j]
   if !put(sh.lit[j]) || col.width > n-at || !fill89(col, out[at:at+col.width]) {return nil,errRecipe89}
   at += col.width
  }
 }
 '''+s[b:]
s+='''

func TestLR89AlternatePaired(t *testing.T){
 for _,family:=range []string{"Apache","OpenSSH","HDFS","control-engine-source","control-entropy"}{
  frames:=vectors89(t,family)
  for i:=0;i<12;i++{
   for j:=0;j<3;j++{
    mode:=(i+j)%3
    d:=decoder89{columns:mode==2}
    for _,x:=range frames{
     got,e:=d.get(x,mode!=0);if e!=nil||sha256.Sum256(got)!=x.digest{t.Fatal("alternate exactness",family,mode,e)}
    }
    if family=="control-engine-source"||family=="control-entropy"{continue}
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a);t0:=time.Now()
    for k:=0;k<24;k++{
     for _,x:=range frames{
      got,e:=d.get(x,mode!=0)
      if e!=nil||sha256.Sum256(got)!=x.digest{t.Fatal("alternate timed",family,mode,e)}
     }
    }
    us:=time.Since(t0).Nanoseconds();runtime.ReadMemStats(&b)
    fmt.Printf("ALT89\\t%s\\t%d\\t%d\\t%d\\t%d\\t%d\\n",family,i,mode,us,b.TotalAlloc-a.TotalAlloc,cap(d.digits))
   }
  }
 }
}
'''
Path(sys.argv[2]).write_text(s)
