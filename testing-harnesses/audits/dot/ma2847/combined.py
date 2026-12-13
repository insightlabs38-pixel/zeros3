#!/usr/bin/env python3
from pathlib import Path
import sys
a,b,c=sys.argv[1:]
s=Path(a).read_text()
t=Path(b).read_text()
start=s.index('func scanPackLayout(')
i=s.index('\n',start)+1
assert s[start:i].rstrip().endswith('error) {')
s=s[:i]+'''	if ma2847Word {
		return ma2845Scan(f,size,br,start,visit)
	}
'''+s[i:]
# Same package already imports the standard packages used by the variant.
i=t.index('func ma2845Scan(')
assert 'var ma2847Word' not in s
s+='\n\nvar ma2847Word = os.Getenv("MA2847_IMPL")=="word"\n'+t[i:]
Path(c).write_text(s)
