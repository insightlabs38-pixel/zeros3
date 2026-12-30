from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) FileTreeOpenTabixBED(');b=s.index('func (v *TabixBEDView) Close()',a);openf=s[a:b];a=s.index('func (v *TabixBEDView) Query(',b);queryf=s[a:]
# Parent addition terminates the single-file source.
assert queryf.rstrip().endswith('}') and queryf.count('func (v *TabixBEDView) Query(')==1
openf=openf.replace('FileTreeOpenTabixBED(', 'auditOpenTabix4113(').replace('lim TabixBEDLimits)', 'lim TabixBEDLimits, mode int)').replace('min(lim.LineBytes, 65536)', 'tabixBuffer4113(mode,lim.LineBytes)').replace('tabixBEDLine(r, lim.LineBytes)','tabixLine4113(r,lim.LineBytes,mode)')
queryf=queryf.replace('Query(', 'auditQueryTabix4113(',1).replace('maxScan, maxOutput int64)', 'maxScan, maxOutput int64,mode int)').replace('min(v.lineBytes, 65536)','tabixBuffer4113(mode,v.lineBytes)').replace('tabixBEDLine(r, v.lineBytes)','tabixLine4113(r,v.lineBytes,mode)')
helper='''func tabixBuffer4113(mode,limit int)int{if mode==0{return min(limit,65536)};return 65536}
func tabixLine4113(r *bufio.Reader,maxLine,mode int)([]byte,error){
 if mode<2{return tabixBEDLine(r,maxLine)}
 p,e:=r.ReadSlice('\\n');if len(p)>maxLine{return nil,fmt.Errorf("Tabix BED: row bound")}
 if e!=bufio.ErrBufferFull{if e==io.EOF&&len(p)>0{return p,nil};return p,e}
 out:=append([]byte(nil),p...)
 for {p,e:=r.ReadSlice('\\n');if len(p)>maxLine-len(out){return nil,fmt.Errorf("Tabix BED: row bound")};out=append(out,p...);if e==bufio.ErrBufferFull{continue};if e==io.EOF&&len(out)>0{return out,nil};return out,e}
}
'''
Path(sys.argv[2]).write_text('package main\nimport("bufio";"context";"fmt";"io";"math";"sort")\n'+helper+openf+queryf)
