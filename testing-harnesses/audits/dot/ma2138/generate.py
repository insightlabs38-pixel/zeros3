from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agScan(');b=s.index('// agOpenGroup',a)
q=s[a:b]
old='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
q=q.replace(old,old+'''
 return agScanAt(b,seq,from,0)
}
func agScanAt(b []byte, seq uint64, from, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {''')
q=q.replace('return ents, off, false, damaged','return ents, base+off, false, damaged')
q=q.replace('seq, off, next','seq, base+off, base+next').replace('return ents, off + n, true, damaged','return ents, base+off+n, true, damaged')
q=q.replace('agLoc{seq, off, n, kind}', 'agLoc{seq, base+off, n, kind}')
s=s[:a]+q+s[b:]
a=s.index('func agOpenGroup(');b=s.index('// apply makes',a)
q=s[a:b]
old='''b, err := io.ReadAll(io.NewSectionReader(f, 0, g.size))
	if err != nil {
		f.Close()
		return nil, err
	}
	g.ents, g.end, g.sealed, g.damaged = agScan(b, seq, agHeaderLen)'''
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2138Mode.Load()
    base,from := int64(0),int64(agHeaderLen)
    if mode&1!=0 {base,from=agHeaderLen,0}
    available:=g.size-base
    var b []byte
    if mode&2!=0 && available>=0 && available<=agTargetBytes {
        b=make([]byte,available)
        n,e:=f.ReadAt(b,base)
        if e!=nil&&e!=io.EOF {f.Close();return nil,e}
        b=b[:n]
    } else {
        var e error
        b,e=io.ReadAll(io.NewSectionReader(f,base,available))
        if e!=nil {f.Close();return nil,e}
    }
    g.ents,g.end,g.sealed,g.damaged=agScanAt(b,seq,from,base)''')
p.write_text(s[:a]+'var ma2138Mode atomic.Int32\n\n'+q+s[b:])
