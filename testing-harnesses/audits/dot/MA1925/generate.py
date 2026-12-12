"""Test exact run verification without constructing a doomed decoded directory."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func openAuthSimilarityRun(")
b=s.index("// lookup bounds reads",a)
v=s[a:b].replace("func openAuthSimilarityRun(","func ma1925Open(")
old="(*authSimilarityRun, error) {"
assert v.count(old)==1
v=v.replace(old,old+"""
 if ma1925Mode==0 {return openAuthSimilarityRun(src,size)}
 retain:=ma1925Mode&2==0""")
old="generation: gen, count: uint32(count), directory: make([]uint32, len(directory)/4)}"
assert v.count(old)==1
v=v.replace(old,"""generation:gen,count:uint32(count)}
 directoryCount:=len(directory)/4
 if retain{r.directory=make([]uint32,directoryCount)}""")
v=v.replace("for i := range r.directory {","for i:=range directoryCount {")
v=v.replace("r.directory[i], prev = off, off","if retain {r.directory[i]=off};prev=off")
old="""body := io.NewSectionReader(src, layout.base, size-layout.base-4)
	reader := bufio.NewReaderSize(io.TeeReader(body, verified), 64<<10)
	var raw [authSimilarityMaxEntry]byte
	for bucket := 0; bucket+1 < len(r.directory); bucket++ {
		start, end := r.directory[bucket], r.directory[bucket+1]"""
new="""bodyBytes:=size-layout.base-4
 body:=io.NewSectionReader(src,layout.base,bodyBytes)
 bufBytes:=64<<10
 if ma1925Mode&1!=0{bufBytes=scanBufSize(bodyBytes,bufBytes)}
 reader:=bufio.NewReaderSize(io.TeeReader(body,verified),bufBytes)
 var raw [authSimilarityMaxEntry]byte
 start:=uint32(0)
 for bucket:=0;bucket+1<directoryCount;bucket++{
  var end uint32
  if retain {end = r.directory[bucket+1]} else {end=binary.LittleEndian.Uint32(directory[4*(bucket+1):])}"""
assert v.count(old)==1
v=v.replace(old,new)
needle="r.highestID = max(r.highestID, id)\n\t\t}\n\t}"
assert v.count(needle)==1
v=v.replace(needle,"r.highestID = max(r.highestID, id)\n\t\t}\n start=end\n\t}")
p.write_text(s[:b]+"var ma1925Mode int\n\n"+v+s[b:])
