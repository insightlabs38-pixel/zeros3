from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='"flat-list", "flat-bitmap", "flat-runs", "flat-adaptive"'
assert s.count(a)==2
s=s.replace(a,a+', "packed", "tiled"')
o='''			} else {
				ps[i] = lr65CompileFlat(f, ops[i], mode-lr65Adaptive)
			}'''
assert s.count(o)==1
s=s.replace(o,'''            } else if mode<=2*lr65Adaptive {
                ps[i]=lr65CompileFlat(f,ops[i],mode-lr65Adaptive)
            } else if mode==2*lr65Adaptive+1 {
                ps[i]=lr65CompilePacked(f,ops[i])
            } else {
                ps[i]=lr65CompileTiles(f,ops[i])
            }''')
o='''				for mode := lr65List; mode <= 2*lr65Adaptive; mode++ {'''
assert s.count(o)==1
s=s.replace(o,'''                for mode:=lr65List;mode<=2*lr65Adaptive+2;mode++ {''')
o='''					} else {
						p = lr65CompileFlat(f, op, mode-lr65Adaptive)
					}'''
assert s.count(o)==1
s=s.replace(o,'''                    } else if mode<=2*lr65Adaptive {
                        p=lr65CompileFlat(f,op,mode-lr65Adaptive)
                    } else if mode==2*lr65Adaptive+1 {
                        p=lr65CompilePacked(f,op)
                    } else {
                        p=lr65CompileTiles(f,op)
                    }''')
Path(sys.argv[2]).write_text(s)
