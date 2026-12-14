from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:]);s=a.read_text().split('func TestMA3191WarmGraph')[0]
s=s.replace('\n "runtime"','').replace('\n "time"','').replace('\n "fmt"','\n "fmt"\n "encoding/json"\n "sync"')
c.write_text(s+b.read_text())
