from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('LR333','LR335').replace('GroupSigned','ReclaimSigned')
s=s.replace('"strconv"\n','')
a=s.index('\tgroup, err := strconv.ParseInt')
b=s.index('\n\tdemandOnly657',a)
s=s[:a]+''' punch335=os.Getenv("LR335_MODE")=="punch"
 defer func(){concurrentReceipts660=false;punch335=false}()
'''+s[b:]
s=s.replace('base := rs.snapshot()','base := rs.snapshot();oldPunch,oldReclaimed:=punches335.Load(),reclaimed335.Load()')
s=s.replace('pattern=%s group=%d requests=', 'pattern=%s mode=%s requests=')
s=s.replace('cap, pattern, group, 96*','cap, pattern, os.Getenv("LR335_MODE"), 96*')
s=s.replace('alloc=%d exact=true','alloc=%d punches=%d reclaimed=%d exact=true')
s=s.replace('after.TotalAlloc-before.TotalAlloc)', 'after.TotalAlloc-before.TotalAlloc,punches335.Load()-oldPunch,reclaimed335.Load()-oldReclaimed)')
Path(argv[2]).write_text(s)
