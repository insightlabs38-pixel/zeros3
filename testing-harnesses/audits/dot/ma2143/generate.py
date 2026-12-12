from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agScan('); b=s.index('// agOpenGroup',a)
q=s[a:b]
decl='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert q.count(decl)==1
q=q.replace(decl,decl+"""
 return agScanScratch(b,seq,from,nil)
}
func agScanScratch(b []byte, seq uint64, from int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {
    ents=scratch[:0]
""")
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agRewrite');b=s.index('// agRegroupLocked',a);q=s[a:b]
old='''for _, g := range victims {
		b, err := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		if err != nil {
			return err
		}'''
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2143Mode.Load()
 var scratch []byte
 var entries []agEnt
 if mode&1!=0 {
     var n int64
     for _,g:=range victims {if g.end<=2*agTargetBytes {n=max(n,g.end)}}
     scratch=make([]byte,n)
 }
 var retained int64
 for _,g:=range victims {
    var b []byte
    var err error
    reusable:=mode&1!=0 && g.end>=0 && g.end<=int64(cap(scratch))
    if reusable {
        if reusable {
            if int64(cap(scratch))<g.end {scratch=make([]byte,g.end)}
            b=scratch[:g.end]
        } else {
            b=make([]byte,g.end)
        }
        var n int
        n,err=g.f.ReadAt(b,0)
        b=b[:n]
        if err==io.EOF {err=nil}
    } else {
        b,err=io.ReadAll(io.NewSectionReader(g.f,0,g.end))
    }
    if err!=nil {return err}
    borrowed:=false''')
old='frames = append(frames, b[e.loc.off:e.loc.off+e.loc.n])'
assert q.count(old)==1
q=q.replace(old,'''body:=b[e.loc.off:e.loc.off+e.loc.n]
            if reusable {
                body=slices.Clone(body)
                retained+=int64(cap(body))
            } else if !borrowed {
                retained+=int64(cap(b))
                borrowed=true
            }
            frames=append(frames,body)''')
q=q.replace('ents, _, _, dmg := agScan(b, g.seq, agHeaderLen)','''ents, _, _, dmg := agScanScratch(b, g.seq, agHeaderLen, entries)
        if mode&2!=0 && g.end<=2*agTargetBytes {
           entries=ents[:0]
        } else {
           entries=nil
        }''')
q=q.replace('if len(frames) > 0 {','ma2143Retained.Store(retained)\n ma2143Scratch.Store(int64(cap(scratch)))\n if len(frames) > 0 {',1)
p.write_text(s[:a]+q+s[b:]+'\nvar ma2143Mode atomic.Int32\nvar ma2143Retained,ma2143Scratch atomic.Int64\n')
