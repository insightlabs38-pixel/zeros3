from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agScan(');b=s.index('// agOpenGroup',a)
q=s[a:b]
old='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert q.count(old)==1
q=q.replace(old,old+'''
 return agScanAt(b,seq,from,0)
}

// agScanAt scans the same frames in a window beginning at base. Frame
// addresses and damage offsets always refer to the whole group file.
func agScanAt(b []byte, seq uint64, from, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {''')
q=q.replace('return ents, off, false, damaged','return ents, base+off, false, damaged')
q=q.replace('seq, off, next','seq, base+off, base+next').replace('return ents, off + n, true, damaged','return ents, base+off+n, true, damaged')
q=q.replace('agLoc{seq, off, n, kind}', 'agLoc{seq, base+off, n, kind}')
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
q=q.replace(old,'''base := g.end
            if base < 0 || base > fi.Size() {
                base = 0 // preserve the previous full view on a shrink
            }
            b, err := agReadTailWindow(g.f, base, fi.Size()-base)
            if err != nil { return err }
            g.size = fi.Size()
            ents, end, sealed, dmg := agScanAt(b, g.seq, g.end-base, base)''')
s=s[:a]+q+'''// agReadTailWindow bounds eager allocation to an ordinary group size.
// A short read due to a changing file is handled by the ordinary scan.
func agReadTailWindow(f *os.File, off, size int64) ([]byte, error) {
    if size == 0 {
        return nil, nil
    }
    if size > agTargetBytes {
        return io.ReadAll(io.NewSectionReader(f, off, size))
    }
    b := make([]byte, size)
    n, err := f.ReadAt(b, off)
    if err != nil && err != io.EOF {
        return nil, err
    }
    return b[:n], nil
}

'''+s[b:]
p.write_text(s)
