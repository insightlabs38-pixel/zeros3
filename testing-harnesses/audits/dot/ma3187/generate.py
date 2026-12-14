from pathlib import Path
import subprocess,sys
owner,oldpatch,out=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3185/generate.py'),str(owner),str(oldpatch),str(out)],check=True)
s=out.read_text()
a=s.index('var ma3185Mode')
b=s.index('// Hash the exact legacy',a)
s=s[:a]+s[b:]
marker='''        if len(d.Entries)==0 && ma3185Mode.Load()&2!=0{
            d.Entries=make([]snapshotEntryV1,0,min(i.rows,4096))
        }
'''
assert s.count(marker)==1
s=s.replace(marker,'')
assert s.count('ma3185Mode.Load()&1==0')==2
s=s.replace('ma3185Mode.Load()&1==0','false')
assert 'ma3185Mode' not in s
out.write_text(s)
