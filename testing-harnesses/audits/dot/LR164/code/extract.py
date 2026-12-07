import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
a=s.index('type clockShard[V any]')
b=s.index('// manifestCache is',a)
pathlib.Path(sys.argv[2]).write_text('package main\nimport("sync";"sync/atomic";"time")\n'+s[a:b])
