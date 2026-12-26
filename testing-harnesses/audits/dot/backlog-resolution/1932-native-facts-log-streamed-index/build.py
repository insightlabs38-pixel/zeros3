import pathlib,sys,difflib
base=pathlib.Path(sys.argv[1]).read_text();d=pathlib.Path(sys.argv[2])
a=base.index('func (l *factsLog) open(s *Store)');z=base.index('\nfunc (l *factsLog) get',a)
stock=base[a:z].replace('func (l *factsLog) open(', 'func (l *factsLog) stockOpen1932(',1)
(d/'stock_oracle_test.go').write_text('package main\nimport("encoding/binary";"os")\n'+stock)
helper='''// factsScanIndex indexes one private, exclusively opened generation in bounded
// sequential windows. All bytes in the fixed file snapshot are read before the
// caller publishes the provisional index, just as in the whole-file reader.
func factsScanIndex(f *os.File, size int64) (map[factsKey][2]int64, int64, error) {
    at := map[factsKey][2]int64{}
    r := bufio.NewReaderSize(io.NewSectionReader(f, 0, size), 64<<10)
    var off int64
    var h [factsHead]byte
    for size-off >= factsHead+8 {
        if _, err := io.ReadFull(r, h[:]); err != nil {
            return nil, 0, err
        }
        n := int64(binary.LittleEndian.Uint32(h[:4]))
        if n > size-off-factsHead-8 {
            // A truncated final record is ignored, but still read the exact
            // remaining snapshot so a later I/O failure never installs state.
            if _, err := r.Discard(int(size-off-factsHead)); err != nil {
                return nil, 0, err
            }
            return at, off, nil
        }
        if _, err := r.Discard(int(n+8)); err != nil {
            return nil, 0, err
        }
        at[factsKey(h[4:])] = [2]int64{off+factsHead,n}
        off += factsHead+n+8
    }
    if _, err := r.Discard(int(size-off)); err != nil {
        return nil, 0, err
    }
    return at, off, nil
}

'''
s=base[:a]+helper+base[a:]
old='''\t\tb, err := readAllLimited(f, factsLogMax+(4<<20))'''
new='''\t\tif !s.sharedOpen {
            if st, e := f.Stat(); e == nil && st.Mode().IsRegular() && st.Size() >= 256<<10 {
                if st.Size() > factsLogMax+(4<<20) {
                    f.Close()
                    continue
                }
                at, end, e := factsScanIndex(f, st.Size())
                if e != nil {
                    f.Close()
                    continue
                }
                g.at, g.f, g.size = at, f, end
                continue
            }
        }
\t\tb, err := readAllLimited(f, factsLogMax+(4<<20))'''
assert s.count(old)==1;s=s.replace(old,new)
(d/'native.patch').write_text(''.join(difflib.unified_diff(base.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
