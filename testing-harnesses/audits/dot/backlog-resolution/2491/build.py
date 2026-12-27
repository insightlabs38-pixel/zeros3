from pathlib import Path
import sys,subprocess
s=Path(sys.argv[1]).read_text()
q='\t\tdiff("owner "+o.Name, x.State+" "+strings.Join(x.Buckets, ","), o.State+" "+strings.Join(o.Buckets, ","))'
assert s.count(q)==1
s=s.replace(q,'\t\tdiff("owner "+o.Name+" name", x.Name, o.Name)\n'+q,1)
Path(sys.argv[2]).write_text(s);subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
