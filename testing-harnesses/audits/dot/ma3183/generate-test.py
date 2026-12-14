from pathlib import Path
import sys
profile,body,out=map(Path,sys.argv[1:])
s=profile.read_text()
a=s.index('func TestMA3163ReleaseAllocationAttribution')
b=s.index('\n\tfor i := 0; i < 2;',a)
s=s[a:b]
i=s.index('\tif runtime.MemProfileRate')
j=s.index('\troot :=',i)
s=s[:i]+s[j:]
s=s.replace('TestMA3163ReleaseAllocationAttribution','TestMA3183ScopedBackgroundBudget')
out.write_text('package main\nimport("bytes";"compress/gzip";"crypto/sha256";"io";"net/http";"net/http/httptest";"os";"path/filepath";"testing")\n'+s+"\n"+body.read_text())
