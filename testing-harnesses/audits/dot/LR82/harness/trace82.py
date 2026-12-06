from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
a=src.index('func (c *remoteDiskCache) get(')
i=src.index('\n',a)+1
src=src[:i]+'''\tfmt.Printf("P82\\t%s\\t%d\\t%d\\n", name,idx,n)
'''+src[i:]
a=src.index('func (c *remoteDiskCache) put(')
b=src.index('\n// drop clears',a)
x=src[a:b]
old='\tc.stats.DiskWrites.Add(1)'
assert x.count(old)==1
x=x.replace(old,old+'''\n\tfmt.Printf("PUT82\\t%s\\t%d\\t%d\\n", name,idx,len(data))''')
Path(sys.argv[2]).write_text(src[:a]+x+src[b:])
