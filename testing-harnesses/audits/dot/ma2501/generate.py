from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func readSyncFileRange(');b=s.index('\n}',a)+3
Path(sys.argv[2]).write_text('package main\nimport ("io";"os")\n'+s[a:b]+'\n')
