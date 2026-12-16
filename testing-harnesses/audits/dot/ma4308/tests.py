from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text().replace('TestMA4302ListPlacementCensus','TestMA4308ListPlacementPhysical')
a=s.index('\t\t\tbase := ma4302Census')
b=s.index('\n\t\t}',a)
s=s[:a]+'''			ma4308Measure(t,e.s,snap,page,kind,warm)
'''+s[b:]
s=s.replace('MA4302 exact signed page and physical manifest census','MA4308 exact signed page and verified native physical batches')
q.write_text(s)
