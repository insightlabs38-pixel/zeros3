from pathlib import Path
import sys
old,body,out=map(Path,sys.argv[1:])
s=old.read_text()
i=s.index('func ma3175WideSnapshot')
j=s.index('func ma3175Heap',i)
k=s.index('func ma3184Names')
header='package main\nimport("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"encoding/hex";"fmt";"io";"os";"path/filepath";"slices";"sort";"strings";"testing";"time")\n'
out.write_text(header+s[i:j]+s[k:]+"\n"+body.read_text())
