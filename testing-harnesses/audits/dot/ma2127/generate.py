from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('// verifySegments hashes every segment file in full')
b=s.index('func (s *sealSegRef) verify(',a)
q=s[a:b]
old='''todo := make(chan *sealSegRef, len(st.segs))
	for _, s := range st.segs {
		todo <- s
	}
	close(todo)'''
assert q.count(old)==1
q=q.replace(old,'todo := sealVerifyWork(st.segs)')
old='''buf := make([]byte, 1<<20)
			for s := range todo {'''
assert q.count(old)==1
q=q.replace(old,'''var buf []byte
            for s := range todo {
                need := 1 << sealVerifySizeClass(s.meta.Size)
                if len(buf) < need {
                    buf = make([]byte, need)
                }''')
helper='''// sealVerifySizeClass classifies only temporary verifier scratch. The
// descriptor range and on-disk digest must still be checked in full.
func sealVerifySizeClass(stored int64) int {
    body := min(int64(1<<20), max(int64(1), stored-32))
    return bits.Len64(uint64(body-1))
}

// sealVerifyWork orders independent verification tasks, not the persisted
// segment chain. Largest classes first keep per-worker scratch from
// growing through a succession of smaller allocations.
func sealVerifyWork(segs []*sealSegRef) <-chan *sealSegRef {
    var tiers [21][]*sealSegRef
    for _, seg := range segs {
        i := sealVerifySizeClass(seg.meta.Size)
        tiers[i] = append(tiers[i], seg)
    }
    todo := make(chan *sealSegRef, len(segs))
    for i := len(tiers)-1; i>=0; i-- {
        for _, seg := range tiers[i] {
            todo <- seg
        }
    }
    close(todo)
    return todo
}

'''
p.write_text(s[:a]+helper+q+s[b:])
