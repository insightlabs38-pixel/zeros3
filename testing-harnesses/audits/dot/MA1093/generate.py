from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func repPQpageFinish(')
b=s.index('// seg rebuilds',a)
q=s[a:b]
o='''		payload = append(append(make([]byte, 0, len(levels)+len(v)), levels...), v...)'''
n='''        n := len(levels) + len(v)
        if int64(n) != int64(pg.Comp) {
            return nil, repPQrecipeErr("page payload is %d bytes, its header says %d", n, pg.Comp)
        }
        out := make([]byte, 0, len(s.Hdr)+n)
        out = append(out, s.Hdr...)
        out = append(out, levels...)
        return append(out, v...), nil'''
assert q.count(o)==1
(p/'src'/'zeros3.go').write_text(s[:a]+q.replace(o,n,1)+s[b:])
