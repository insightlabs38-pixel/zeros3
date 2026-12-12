from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agScan(');b=s.index('// agOpenGroup',a)
q=s[a:b]
decl='func agScan(b []byte, seq uint64, from int64) (ents []agEnt, end int64, sealed bool, damaged []string) {'
assert q.count(decl)==1
if "func agScanAt(" in q:
    at = "func agScanAt(b []byte, seq uint64, from, base int64) (ents []agEnt, end int64, sealed bool, damaged []string) {"
    assert q.count(at)==1
    q=q.replace(at,at+'''
        return agScanAtEntries(b,seq,from,base,nil)
    }
    func agScanEntries(b []byte, seq uint64, from int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {
        return agScanAtEntries(b,seq,from,0,scratch)
    }
    func agScanAtEntries(b []byte, seq uint64, from, base int64, scratch []agEnt) (ents []agEnt, end int64, sealed bool, damaged []string) {
        ents = scratch[:0]
    ''')
else:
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
    // the read-all path for isolated and unusually large victims. Dense
    // groups keep their exact read backing instead of cloning most of it.
    var groupScratch []byte
    var entryScratch []agEnt
    var largest int64
    var bounded, sparse int
    var sparseVictim []bool
    if len(victims) >= 2 {
        sparseVictim = make([]bool, len(victims))
        x.mu.RLock()
        for i, g := range victims {
            if g.end > 0 && g.end <= 2*agTargetBytes {
                bounded++
                if g.live <= (g.end-agHeaderLen)/2 {
                    sparseVictim[i] = true
                    largest = max(largest,g.end)
                    sparse++
                }
            }
        }
        x.mu.RUnlock()
        if sparse >= 2 {
            groupScratch = make([]byte, largest)
        }
    }
    for i, g := range victims {
        var b []byte
        var err error
        var reuse []agEnt
        exact := bounded >= 2 && g.end > 0 && g.end <= 2*agTargetBytes
        staging := len(groupScratch) != 0 && sparseVictim[i]
        if exact {
            if staging {
                b = groupScratch[:g.end]
            } else {
                b = make([]byte,g.end)
            }
            var n int
            n, err = g.f.ReadAt(b, 0)
            if err == io.EOF {
                err = nil // same EOF behavior as the section reader
            }
            b, reuse = b[:n], entryScratch
        } else {
            b, err = io.ReadAll(io.NewSectionReader(g.f, 0, g.end))
        }
        if err != nil {
            return err
        }
        ents, _, _, dmg := agScanEntries(b, g.seq, agHeaderLen, reuse)
        if exact {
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
