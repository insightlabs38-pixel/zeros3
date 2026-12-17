from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('4442','4552').replace('TestMA4552TraceGeometryNative','TestMA4552SignedOffloadIndex')
s=s.replace('\n\t"encoding/json"','').replace('\n\t"os"','')
a=s.index('\tvar tz replay4552')
z=s.index('\tdb, ahead, cache',a)
s=s[:a]+'''	var tz replay4552
	tz.Objects=[]struct{ID, Size int}{{0,4<<20},{1,3<<20}}
	for j:=0;j<32;j++{
		for _,o:=range tz.Objects{
			n:=4096
			if j % 4 == 0 { n=65536 }
			pos:=(j*313337+65519)%(o.Size-n)
			tz.Reads=append(tz.Reads,struct{ID,MS,Lo,Hi int}{o.ID,j,pos,pos+n-1})
		}
	}
	for _,o:=range tz.Objects{
		tz.Reads=append(tz.Reads,struct{ID,MS,Lo,Hi int}{o.ID,32,0,o.Size-1})
	}
	var e error
'''+s[z:]
s=s.replace('for round := range 2','for round := range 1')
s=s.replace('b[i+j] = byte(bits >> uint(8*j))','''b[i+j] = byte(bits >> uint(8*j))
				if o.ID == 1 && (i+j)%192 < 160 {
					b[i+j] = byte(((i+j)/192)%16)
				}''')
b.write_text(s)
