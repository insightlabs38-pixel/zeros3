import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a=s.index('func (x *dwDcoreWIndex) bestNear(');b=s.index('\n// WStats',a)
q=s[a:b]
old='''\t\t\tif !ok {
                f = v.forward(o, t[i:])
'''.replace('                ','\t\t\t\t')
assert q.count(old)==1
new='''\t\t\tif !ok {
                if v.mem!=nil {
                    upperF:=min(int64(len(t)-i),v.size-o)
                    upper:=upperF+min(int64(i-lo),o)
                    if loc>0&&(hint<0||o-hint>dwDcoreNearRadius||hint-o>dwDcoreNearRadius){upper-=int64(loc)}
                    dw4959Probe.Add(1)
                    if upperF<int64(x.p.Window)||upper<=int64(score){
                        dw4959Eligible.Add(1)
                        if dw4959Skip {dw4959Skipped.Add(1);slot=(slot+1)&x.tmask;continue}
                    }
                }
                f = v.forward(o, t[i:])
'''.replace('                ','\t\t\t\t')
q=q.replace(old,new)
s=s[:a]+q+s[b:]
p.write_text(s+'\nvar dw4959Skip bool\nvar dw4959Probe,dw4959Eligible,dw4959Skipped atomic.Uint64\n')
