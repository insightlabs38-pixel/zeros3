from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
r=Path(__file__).resolve().parents[1]
with tempfile.TemporaryDirectory() as d:
 d=Path(d)
 def gen(stage,source,dest):
  subprocess.run([sys.executable,str(r/stage/'generate.py'),str(source),str(dest)],check=True)
 gen('ma3620',a,d/'selection')
 gen('ma3644',d/'selection',d/'base')
 gen('ma3670',a,d/'proof')
 s=(d/'base').read_text()
 p=(d/'proof').read_text()
 start='func (s *Store) planPruneHistoryView('
 end='// buildPruneFrames groups'
 patch=p[p.index(start):p.index(end)].replace('ma3670Count','pruneHistoryRowCount').replace('ma3670Reserve','estimatePruneHistoryCapacity')
 assert s.count(start)==1 and s.count(end)==1
 b.write_text(s[:s.index(start)]+patch+s[s.index(end):])
