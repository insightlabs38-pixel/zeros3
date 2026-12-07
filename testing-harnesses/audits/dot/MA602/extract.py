from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text();i=s.index('type digestTable struct {');j=s.index('\n}',s.index('func (t *digestTable) grow()',i))+2
b.write_text('package main\nimport("encoding/binary";"os";"time")\n'+s[i:j]+'\n')
