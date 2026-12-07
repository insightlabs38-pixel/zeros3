from pathlib import Path
import sys
src,dst,ext=map(Path,sys.argv[1:])
s=src.read_text().replace('"fmt"','"fmt"\n"math"\n"slices"').replace('TestLR293NativeLeafRate','TestLR294PaidPackRate').replace('"LR293_DATA"','"LR294_DATA"').replace('"noaa-mlo"}','"noaa-mlo","har-holdout"}')
s=s.replace('l.alt, e = lr293Offer(w, l.plain)','if !lr294Gate(l.plain) { continue }; l.alt, e = lr293Offer(w, l.plain)')
assert s.count('if !lr294Gate')==1
# Original simulation chooses from only nonempty admissible candidates.
s=s.replace('len(l.alt) < min(l.hot, l.cold)','len(l.alt)>0 && len(l.alt) < min(l.hot, l.cold)')
s=s.replace('t.Logf("LR293 family=', 'lr294Price(t,label,codec,stored,leaves,wire)\n t.Logf("LR293 family=')
# Only the paid/new result is used: the LR293 totals are incomplete in the
# second pass because gate-refused leaves never enter the transformed loop.
s='\n'.join(l for l in s.split('\n') if 't.Logf("LR293 family=' not in l)
s=s.replace('var hot, cold, hotNew, coldNew, changedHot, changedCold, maxLeaf int','var hot, cold, hotNew, coldNew, changedHot, changedCold, maxLeaf int\n _ = hot;_ = cold;_ = hotNew;_ = coldNew;_ = changedHot;_ = changedCold')
dst.write_text(s+'\n'+ext.read_text())
