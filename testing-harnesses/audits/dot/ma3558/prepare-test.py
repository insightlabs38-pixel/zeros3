from pathlib import Path
import subprocess
import sys
import tempfile
root=Path(__file__).resolve().parent
archive=root/'archive'
with tempfile.TemporaryDirectory() as d:
    test=[]
    for tag in ('part','cursor'):
        target=Path(d)/(tag+'.go')
        subprocess.run([sys.executable,str(archive/(tag+'-oracle.py')),
                        str(root.parent/'ma3382/upstream/zeros3.go'),
                        str(archive/(tag+'-fixture.txt')),str(target)],check=True)
        text=target.read_text()
        start=text.index('func ')
        test.append(text[start:])
out='''package main

import (
 "fmt"
 "math"
 "reflect"
 "runtime"
 "sort"
 "strings"
 "testing"
 "time"
)
'''+''.join(test)+(root/'measure.inc').read_text()
(root/'ma3558_test.go').write_text(out)
