from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agScan(');b=s.index('// agOpenGroup',a)
q=s[a:b]
old='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert q.count(old)==1
q=q.replace(old,old+'''
 return agScanFrom(b,seq,from,0)
}

func agScanFrom(b []byte, seq uint64, from, bias int64) (ents []agEnt, end int64, sealed bool, damaged []string) {''')
q=q.replace('return ents, off, false, damaged','return ents, bias+off, false, damaged')
q=q.replace('seq, off, next','seq, bias+off, bias+next').replace('return ents, off + n, true, damaged','return ents, bias+off+n, true, damaged')
q=q.replace('agLoc{seq, off, n, kind}', 'agLoc{seq, bias+off, n, kind}')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agTailLocked(');b=s.index('// agLookup',a)
q=s[a:b]
old='''b, err := io.ReadAll(io.NewSectionReader(g.f, 0, fi.Size()))
			if err != nil {
				return err
			}
			g.size = fi.Size()
			ents, end, sealed, dmg := agScan(b, g.seq, g.end)'''
assert q.count(old)==1
q=q.replace(old,'''base, off := int64(0), g.end
            mode:=ma2131Mode.Load()
            if mode&1!=0 && g.end>=0 && g.end<=fi.Size() {
              // Previously indexed records are unchanged; only the
              // append reader uses this already established offset.
              base,off=g.end,0
            }
            remaining:=fi.Size()-base
            var b []byte
            if mode&2!=0 && remaining<=1<<20 {
               b=make([]byte,remaining)
               if n,e:=g.f.ReadAt(b,base);e!=nil && e!=io.EOF {
                   return e
               } else {b=b[:n]}
            } else {
               var e error
               b,e=io.ReadAll(io.NewSectionReader(g.f,base,remaining))
               if e!=nil {return e}
            }
            g.size = fi.Size()
            ents,end,sealed,dmg:=agScanFrom(b,g.seq,off,base)''')
p.write_text(s[:a]+'var ma2131Mode atomic.Int32\n\n'+q+s[b:])
s=p.read_text()
a=s.index('func (s *Store) agTailLocked(');b=s.index('// agLookup',a)
q=s[a:b]
old='if fi.Size() != g.size {'
assert q.count(old)==1
q=q.replace(old,old+'\n if ma2136Observer.Load()==s {ma2136TailReads.Add(1)}')
p.write_text(s[:a]+'var ma2136TailReads atomic.Int64\nvar ma2136Observer atomic.Pointer[Store]\n\n'+q+s[b:])
