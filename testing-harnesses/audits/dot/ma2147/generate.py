from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agScan(');b=s.index('// agOpenGroup',a)
q=s[a:b]
decl='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert q.count(decl)==1
q=q.replace(decl,decl+'''
    return agScanEntries(b, seq, from, nil)
}
func agScanEntries(b []byte, seq uint64, from int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {
    ents = scratch[:0]
''')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agRewrite');b=s.index('// agRegroupLocked',a)
q=s[a:b]
old='''for _, g := range victims {
		b, err := io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
		if err != nil {
			return err
		}
		ents, _, _, dmg := agScan(b, g.seq, agHeaderLen)'''
assert q.count(old)==1
q=q.replace(old,'''// For a multi-group rewrite, reuse staging for ordinary groups. Keep
    // the read-all path for isolated and unusually large victims. This
    // is only a staging bound, not a limit on valid frames or groups.
    var groupScratch []byte
    var entryScratch []agEnt
    var largest int64
    var ordinary int
    for _, g := range victims {
        if g.end > 0 && g.end <= 2*agTargetBytes {
            largest = max(largest, g.end)
            ordinary++
        }
    }
    if ordinary >= 2 {
        groupScratch = make([]byte, largest)
    }
    for _, g := range victims {
        var b []byte
        var err error
        var reuse []agEnt
        staging := g.end > 0 && g.end <= int64(len(groupScratch))
        if staging {
            var n int
            n, err = g.f.ReadAt(groupScratch[:g.end], 0)
            if err == io.EOF {
                err = nil // same EOF behavior as the section reader
            }
            b, reuse = groupScratch[:n], entryScratch
        } else {
            b, err = io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
        }
        if err != nil {
            return err
        }
        ents, _, _, dmg := agScanEntries(b, g.seq, agHeaderLen, reuse)
        if staging {
            entryScratch = ents[:0]
        }''')
old='frames = append(frames, b[e.loc.off:e.loc.off+e.loc.n])'
assert q.count(old)==1
q=q.replace(old,'''frame := b[e.loc.off:e.loc.off+e.loc.n]
            if staging {
                // The winner must outlive the scratch buffer; a victim's
                // other frames have already been checked but need not stay.
                frame = slices.Clone(frame)
            }
            frames = append(frames, frame)''')
p.write_text(s[:a]+q+s[b:])
