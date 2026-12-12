from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func ma2408Uploads(')
out='package main\n\nimport ("fmt";"reflect";"testing")\n\n'+s[a:].replace('ma2408','ma2412').replace('MA2408','MA2412')
out=out.replace('func TestMA2412UploadListExact','func TestMA2412UploadFrontPageExact')
out=out.replace('func TestMA2412SignedUploadList','func TestMA2412SignedUploadFrontPage')
out=out.replace('func BenchmarkMA2412UploadList','func BenchmarkMA2412UploadFrontPage')
out=out.replace('    b.ReportAllocs();b.ResetTimer()','    ma2412Collect.Store(0);b.ReportAllocs();b.ResetTimer()')
needle='''       ma2412UploadPageSink=p
    }
 })}'''
assert out.count(needle)==1
out=out.replace(needle,'''       ma2412UploadPageSink=p
    }
    b.StopTimer()
    b.ReportMetric(float64(ma2412Collect.Load())/float64(b.N),"collection-ns/op")
 })}''')
Path(sys.argv[2]).write_text(out)
