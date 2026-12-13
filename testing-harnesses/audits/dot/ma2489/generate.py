from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def struct(n):
 a=s.index(f'type {n} struct {{')
 return s[a:s.index('\n}',a)+3]
Path(sys.argv[2]).write_text('package main\n\n'+struct('syncChunkDescriptor')+struct('syncCommitRequest'))
