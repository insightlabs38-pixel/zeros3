from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdEncodeFramed(')
b=s.index('// xdRecode serializes',a)
r=s[a:b]
def rep(r,old,new):
 assert r.count(old)==1,(old,r.count(old))
 return r.replace(old,new,1)
r=rep(r,'copies := make([][]xdOp, len(frames))','''var copies [][]xdOp
 if o.lay != nil { copies = make([][]xdOp, len(frames)) }''')
i=r.index('\t\tfor _, op := range fops {'); j=r.index('\n\t\tif modes[i]', i)
r=r[:i]+'''		if copies != nil {
			n := 0
			for _, op := range fops {
				if op.base >= 0 { n++ }
			}
			if n != 0 {
				fc := make([]xdOp, 0, n)
				for _, op := range fops {
					if op.base >= 0 {
						fc = append(fc, xdOp{tpos: op.tpos, n: op.n, base: op.base, off: op.off})
					}
				}
				copies[i] = fc
			}
		}'''+r[j:]
r=rep(r,'h := append([]byte(xdMagic), ver)','''// Reserve the complete encoded size; the payloads already exist and need only one copy.
 varintLen := func(v uint64) int { return max(1, (bits.Len64(v)+6)/7) }
 need := uint64(len(xdMagic) + 1 + varintLen(uint64(len(target))) + len(sum) + 1 + varintLen(uint64(len(frames))))
 for _, r := range refs {
  need += uint64(len(r.SHA) + varintLen(uint64(r.Size)))
 }
 for i, f := range frames {
  length := len(payloads[i])
  need += uint64(varintLen(uint64(f.span)) + 1 + varintLen(uint64(length))) + uint64(length)
 }
 var h []byte
 if need <= uint64(int(^uint(0)>>1)) { h = make([]byte, 0, int(need)) }
 h = append(append(h, xdMagic...), ver)''')
s=s[:a]+r+s[b:]
q='if ops := xdDemote(f.ops, tgt, f.tpos); demote && ops != nil {'
i=s.index(q);j=s.index('\n\t}\n\tif idx == nil',i)
s=s[:i]+'if demote {\n if ops := xdDemote(f.ops, tgt, f.tpos); ops != nil {'+s[i+len(q):j]+'\n }'+s[j:]
p.write_text(s)
