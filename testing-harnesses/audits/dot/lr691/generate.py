from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old='seal := act != nil && !act.sealed && len(act.damaged) == 0 && act.end > 64<<10 && float64(act.live) < agCompactLive*float64(act.end-agHeaderLen)'
assert s.count(old)==1
new='''eligible := act != nil && !act.sealed && len(act.damaged)==0 && float64(act.live)<agCompactLive*float64(act.end-agHeaderLen)
    seal := eligible && act.end > 64<<10
    if eligible {
        switch lr691Mode.Load() {
        case 1:
            seal=act.end>8<<10
        case 2:
            // Charge a whole 4 KiB floor at both old and surviving
            // sizes. Leave negligible reclaims on the original path.
            before:=(act.end+4095)/4096
            after:=(act.live+agHeaderLen+4095)/4096
            seal=seal || before-after>=2
        }
    }'''
s=s.replace(old,new)
a=s.index('func (s *Store) agWrite(')
sig=s.index('{',a)+1
s=s[:sig]+'''
    if lr691Measuring.Load() {lr691Write.Add(int64(len(b)))}
'''+s[sig:]
p.write_text(s+'\nvar lr691Mode atomic.Int32\nvar lr691Measuring atomic.Bool\nvar lr691Write atomic.Int64\n')
