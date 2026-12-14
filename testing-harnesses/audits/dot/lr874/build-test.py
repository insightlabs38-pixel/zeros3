from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text().split('func TestMA3191WarmGraph')[0]
s=s.replace('\n "runtime"','').replace('\n "time"','').replace('\n "strings"','\n "strings"\n "syscall"')
c.write_text(s+b.read_text())
