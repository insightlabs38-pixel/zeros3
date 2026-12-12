from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2279/generate.py',str(p)],check=True)
s=p.read_text()
a=s.index('func (s *Store) ma2279ScanLooseLive(');z=s.index('\nfunc (s *Store) summarizeTargets',a)
q=s[a:z].replace('ma2279ScanLooseLive(referenced map[string]bool)','ma2282BinaryCensus(referenced *digestTable)',1)
old='''   if !referenced[d.Name()]{continue}
   sum,herr:=decodeHexSHA256(d.Name())
   if herr!=nil{continue}'''
assert q.count(old)==1
q=q.replace(old,'''   sum,ok:=hexDigest(d.Name())
   if !ok||!referenced.has(sum){continue}''')
p.write_text(s[:z]+'\n'+q+s[z:])
