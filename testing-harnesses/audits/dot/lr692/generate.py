from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='seal := act != nil && !act.sealed && len(act.damaged) == 0 && act.end > 64<<10 && float64(act.live) < agCompactLive*float64(act.end-agHeaderLen)'
assert s.count(old)==1
new='''eligible := act != nil && !act.sealed && len(act.damaged)==0 && float64(act.live)<agCompactLive*float64(act.end-agHeaderLen)
    seal := eligible && act.end > 64<<10
    if eligible {
        switch lr692Mode.Load() {
        case 1:
            seal=act.end>8<<10
        case 2:
            // Charge a whole 4 KiB floor at both old and surviving
            // sizes. Leave negligible reclaims on the original path.
            before:=(act.end+4095)/4096
            after:=(act.live+agHeaderLen+4095)/4096
            seal=seal || before-after>=2
        case 3:
            before:=(act.end+4095)/4096
            after:=(act.live+agHeaderLen+4095)/4096
            seal=seal || (before-after>=2 && (before-after)*4096>=2*act.live)
        }
    }'''
s=s.replace(old,new)
a=s.index('func (s *Store) agWrite(')
sig=s.index('{',a)+1
s=s[:sig]+'''
    if lr692Measuring.Load() {lr692Write.Add(int64(len(b)))}
'''+s[sig:]
p.write_text(s+'\nvar lr692Mode atomic.Int32\nvar lr692Measuring atomic.Bool\nvar lr692Write atomic.Int64\n')
