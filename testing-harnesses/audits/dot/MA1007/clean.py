from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('type winShard struct {')
b=s.index('// get returns window',a)
r=s[a:b]
assert r.count('ghostQ      []winKey')==1
r=r.replace('ghostQ      []winKey','ghostQ      []winKey\n\tghostHead   int // oldest slot once ghostQ is full')
old='''	if len(sh.ghostQ) >= winGhost {
		delete(sh.ghost, sh.ghostQ[0])
		sh.ghostQ = sh.ghostQ[1:]
	}
	sh.ghost[k] = struct{}{}
	sh.ghostQ = append(sh.ghostQ, k)'''
new='''	if len(sh.ghostQ) == winGhost {
		delete(sh.ghost, sh.ghostQ[sh.ghostHead])
		sh.ghostQ[sh.ghostHead] = k
		sh.ghostHead = (sh.ghostHead + 1) % winGhost
	} else {
		sh.ghostQ = append(sh.ghostQ, k)
	}
	sh.ghost[k] = struct{}{}'''
assert r.count(old)==1
(p/'source'/'zeros3.go').write_text(s[:a]+r.replace(old,new)+s[b:])
