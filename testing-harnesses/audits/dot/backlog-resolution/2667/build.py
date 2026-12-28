from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='// A failed target read leaves every job without trials (their empty option lists are cached, as serially).'
b='// A failed shared target read leaves each admitted miss unexecuted.\n\t// Do not retain empty options for work that could not read its input;\n\t// already-validated cache hits remain available.'
assert s.count(a)==1;s=s.replace(a,b)
a='''if err != nil {
			run = nil
		}
		target = b'''
b='''if err != nil {
            for _,j:=range run{j.run=false}
			run = nil
		}
		target = b'''
assert s.count(a)==1;s=s.replace(a,b)
p.write_text(s)
