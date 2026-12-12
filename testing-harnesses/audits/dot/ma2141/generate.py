from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) agRewrite');b=s.index('// agRegroupLocked',a);q=s[a:b]
old='''for _, g := range victims {
		b, err := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		if err != nil {
			return err
		}'''
assert q.count(old)==1
q=q.replace(old,'''mode:=ma2141Mode.Load()
 var scratch []byte
 var retained int64
 for _,g:=range victims {
    var b []byte
    var err error
    reusable:=mode==2 && g.end>=0 && g.end<=agTargetBytes
    if (mode!=0 && g.end>=0 && g.end<=agTargetBytes) {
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
q=q.replace('if len(frames) > 0 {','ma2141Retained.Store(retained)\n ma2141Scratch.Store(int64(cap(scratch)))\n if len(frames) > 0 {',1)
p.write_text(s[:a]+q+s[b:]+'\nvar ma2141Mode atomic.Int32\nvar ma2141Retained,ma2141Scratch atomic.Int64\n')
