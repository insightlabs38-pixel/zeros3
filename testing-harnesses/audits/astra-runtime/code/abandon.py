"""Signed disconnect and complete clients in the same run. Generate the
same overlay on AP and on the ramp trial. No code under test is edited."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
edit('preview *= 1024','''preview *= 1024
 every,_ := strconv.Atoi(os.Getenv("DISCONNECT_EVERY"))
 if every<1 {every=1}
 ''')
edit('want := body\n\t\t\t\t\tstatus := 200','''want := body
     stopEarly:=preview>0&&size==0&&i%every==0
     status := 200''')
edit('if preview > 0 && size == 0 {','if stopEarly {')
edit('lat[i] = time.Since(t0).Microseconds()', '''if (stopEarly&&pos!=preview)||(!stopEarly&&pos!=len(want)){t.Error("transfer size",i,pos);return}
     lat[i] = time.Since(t0).Microseconds()''')
a=s.index('\t\tslices.Sort(lat)\n\t\tslices.Sort(first)')
b=s.index('fmt.Printf("case=',a)
s=s[:a]+'''var delivered int64
  for _,cut:=range []bool{false,true}{
   var times,starts []int64
   for i,v:=range lat{
    if cut!=(preview>0&&size==0&&i%every==0){continue}
    times=append(times,v)
    starts=append(starts,first[i])
   }
   k:=len(times)
   if k==0{continue}
   width:=size
   if width==0{width=len(body)}
   if cut{width=preview}
   delivered+=int64(k)*int64(width)
   slices.Sort(times); slices.Sort(starts)
   fmt.Printf("delivery=%s early=%t n=%d bytes=%d first95=%d p50=%d p95=%d p99=%d\\n",spec,cut,k,width,starts[(95*k-1)/100],times[(k-1)/2],times[(95*k-1)/100],times[(99*k-1)/100])
  }
  slices.Sort(lat)
  slices.Sort(first)
  '''+s[b:]
edit('float64(n*size)/wall.Seconds()', 'float64(delivered)/wall.Seconds()')
Path(sys.argv[2]).write_text(s)
