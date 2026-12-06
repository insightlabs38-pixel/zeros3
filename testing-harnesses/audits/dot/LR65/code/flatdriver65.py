from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
data='[]string{"dense", "list", "bitmap", "runs", "adaptive"}'
assert s.count(data)==2
s=s.replace(data,'[]string{"dense", "list", "bitmap", "runs", "adaptive", "flat-list", "flat-bitmap", "flat-runs", "flat-adaptive"}')
s=s.replace('ps := make([]*lr65Prog, len(h.frames))','ps := make([]lr65Plan, len(h.frames))')
s=s.replace('''			} else {
				ps[i] = lr65Compile(f, ops[i], mode)
			}
			if ps[i].inner == nil {''','''            } else if mode<=lr65Adaptive {
                ps[i]=lr65Compile(f,ops[i],mode)
            } else {
                ps[i]=lr65CompileFlat(f,ops[i],mode-lr65Adaptive)
            }
            if !ps[i].ready(){''')
assert 'lr65CompileFlat(f,ops[i]' in s
s=s.replace('''				for mode := lr65List; mode <= lr65Adaptive; mode++ {
					p := lr65Compile(f, op, mode)''','''                for mode:=lr65List;mode<=2*lr65Adaptive;mode++{
                    var p lr65Plan
                    if mode<=lr65Adaptive {p=lr65Compile(f,op,mode)}else{p=lr65CompileFlat(f,op,mode-lr65Adaptive)}
                    if !p.ready(){t.Fatal("synthetic compile",mode)}''')
assert 'synthetic compile' in s
Path(sys.argv[2]).write_text(s)
