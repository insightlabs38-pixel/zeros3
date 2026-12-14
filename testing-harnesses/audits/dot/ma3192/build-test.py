from pathlib import Path
import sys
a,b,c=map(Path,sys.argv[1:])
s=a.read_text()
p=s.index('func ma3175Heap')
q=s.index('func ma3184Names')
r=s.index('func TestMA3188Reproof',q)
s=(s[:p]+s[q:r]+b.read_text()).replace('\n\t"crypto/sha256"','')
s=s.replace('\n\t"runtime"','').replace('\n\t"strconv"','').replace('\n\t"testing"','\n\t"testing"\n\t"sync"')
s=s.replace('os.Getenv("MA3188_ROOT")','os.Getenv("MA3192_ROOT")')
c.write_text(s)
