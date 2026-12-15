from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func (g *nsGen) decodeHistory(')
j=s.index('// skipRef skips',i)
v=s[i:j]
old='out := make([]*historyVersionEntry, 0, n)'
assert v.count(old)==1
v=v.replace('decodeHistory(', 'ma3393DecodeHistory(',1).replace(old,'out := make([]*historyVersionEntry, 0, n+1)')
s=s[:j]+'var ma3393ReserveReplay atomic.Bool\n\n'+v+s[j:]
p='l, err := ns.hist.g.decodeHistory(payload)'
assert s.count(p)==1
s=s.replace(p,'''if ns.replaying && ma3393ReserveReplay.Load() {
        l,err:=ns.hist.g.ma3393DecodeHistory(payload)
        return l,ns.fail(err)
    }
    '''+p)
b.write_text(s)
