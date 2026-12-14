from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA3241","MA3249").replace("ma3241","ma3249")
assert s.count("ma3235Fast.Store(arm == 1)")==1
s=s.replace("defer ma3235Fast.Store(false)","defer ma3235Fast.Store(false)\n defer ma3249Reserve.Store(false)",1)
s=s.replace("ma3235Fast.Store(arm == 1)","ma3235Fast.Store(true)\n ma3249Reserve.Store(arm==1)")
s=s.replace("ma3235Fast.Store(false)\n\t\t\twant","ma3235Fast.Store(true)\n ma3249Reserve.Store(false)\n\t\t\twant")
b.write_text(s)
