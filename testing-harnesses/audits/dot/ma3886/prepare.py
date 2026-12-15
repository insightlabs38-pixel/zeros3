from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text().replace('MA3866','MA3886')
x='ma3844Mode = 3'
assert s.count(x)==1
s=s.replace(x,x+'''
                nativeTrace:=&packTrace{}
                l.s.packTrace=nativeTrace
''')
x='repFetchObserver = nil\n\t\t\t\t\trepSourceObserver = nil'
if s.count(x)!=1:
    x='repFetchObserver=nil\n     repSourceObserver=nil'
assert s.count(x)==1
s=s.replace(x,'''if warm && (nativeTrace.ReadAts.Load()!=0 || nativeTrace.StoredBytes.Load()!=0) {t.Fatal("warm control issued pack IO")}
                    if !warm && nativeTrace.ReadAts.Load()==0 {t.Fatal("cold control never issued pack IO")}
                    t.Logf("MA3886 native family=%s warm=%t shape=%s runs=%d readats=%d opens=%d records=%d physical=%d",
                         family,warm,shape.name,nativeTrace.Runs.Load(),nativeTrace.ReadAts.Load(),nativeTrace.Opens.Load(),nativeTrace.Chunks.Load(),nativeTrace.StoredBytes.Load())
                    l.s.packTrace=nil
                    '''+x)
b.write_text(s)
