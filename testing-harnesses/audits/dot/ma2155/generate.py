from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agReadSeal(');b=s.index('// agScan lists',a)
q=s[a:b]
decl='func agReadSeal(f *os.File, seq uint64, size int64) (ents []agEnt, end int64, ok bool) {'
assert q.count(decl)==1
q=q.replace(decl,decl+'''
    return agReadSealInto(f, seq, size, nil)
}

// agOpenScratch belongs to one group reload. Only a verified sealed group
// may refer to its entries, and the reloader consumes them before reusing it.
type agOpenScratch struct {
    seal []byte
    entries []agEnt
}

func agReadSealInto(f *os.File, seq uint64, size int64, scratch *agOpenScratch) (ents []agEnt, end int64, ok bool) {
''')
old='buf := make([]byte, size-agTrailerLen-so)'
assert q.count(old)==1
q=q.replace(old,'''want := size - agTrailerLen - so
    var buf []byte
    if scratch != nil && want <= agTargetBytes {
        if int64(cap(scratch.seal)) < want {
            scratch.seal = make([]byte, want)
        }
        buf = scratch.seal[:want]
    } else {
        buf = make([]byte, want)
    }''')
old='p = p[k:]\n\tprev := int64(agHeaderLen)'
assert q.count(old)==1
q=q.replace(old,'''p = p[k:]
    // Kind, digest and both varints occupy at least 35 bytes. The cap
    // bounds eager storage without changing which valid seals are read.
    if cnt <= uint64(len(p))/35 && cnt <= uint64(agTargetBytes/(agFrameOver+32)) {
        if scratch == nil {
            ents = make([]agEnt, 0, cnt)
        } else {
            if uint64(cap(scratch.entries)) < cnt {
                scratch.entries = make([]agEnt, 0, cnt)
            }
            ents = scratch.entries[:0]
        }
    }
	prev := int64(agHeaderLen)''')
s=s[:a]+q+s[b:]
a=s.index('func agOpenGroup(');b=s.index('// apply makes',a);q=s[a:b]
decl='func agOpenGroup(path string, seq uint64) (*agGroup, error) {'
assert q.count(decl)==1
q=q.replace(decl,decl+'''
    return agOpenGroupInto(path, seq, nil)
}

func agOpenGroupInto(path string, seq uint64, scratch *agOpenScratch) (*agGroup, error) {
''').replace('agReadSeal(f, seq, g.size)','agReadSealInto(f, seq, g.size, scratch)')
s=s[:a]+q+s[b:]
a=s.index('func (s *Store) agReloadLocked(');b=s.index('// agRefresh brings',a);q=s[a:b]
old='for _, q := range seqs {\n\t\tg, err := agOpenGroup(s.agPath(q), q)'
assert q.count(old)==1
q=q.replace(old,'''var scratch agOpenScratch
    for _, q := range seqs {
        g, err := agOpenGroupInto(s.agPath(q), q, &scratch)''')
p.write_text(s[:a]+q+s[b:])
