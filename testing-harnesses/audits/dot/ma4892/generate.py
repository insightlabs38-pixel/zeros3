from pathlib import Path
import sys,subprocess,tempfile

a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4892-compact-native-capture-") as work:
    base=Path(work)/"v1.go"
    native=Path(work)/"v3.go"
    parent=Path(__file__).resolve().parent.parent
    subprocess.run([sys.executable,str(parent/"ma4880/generate.py"),str(a),str(base)],check=True)
    subprocess.run([sys.executable,str(parent/"ma4886/generate.py"),str(base),str(native)],check=True)
    s=native.read_text()

def once(txt,old,new):
    assert txt.count(old)==1,old
    return txt.replace(old,new)

i=s.index("case nativeBatchDescribe:",s.index("func (srv *Server) handleNativeBatch("))
j=s.index("case nativeBatchNegotiate:",i)
m=s[i:j]
m=once(m,"var captured nativeBatchWriter","arm:=compactNativeCaptureMA4892.Load()\n\t\t\tcaptured:=nativeBatchWriter{preSizeCompactDescribeMA4892:arm==2}")
m=once(m,'RawQuery: query.Encode()}}, false)','RawQuery: query.Encode()}}, arm!=0)')
s=s[:i]+m+s[j:]
s=once(s,"item   nativeBatchItem\n}","item   nativeBatchItem\n\tpreSizeCompactDescribeMA4892 bool\n}")
i=s.index("func (w *nativeBatchWriter) Write("); j=s.index("\nfunc decodeNativeBatch",i)
m=s[i:j]
m=once(m,"w.item.Body = append(w.item.Body, body...)",'''	if w.preSizeCompactDescribeMA4892 && w.item.Body==nil && w.item.Status==http.StatusOK {
		if n,err:=strconv.Atoi(w.header.Get("Content-Length"));err==nil && n>=len(body) && n<=maxNativeBatchBytes {
			w.item.Body=make(json.RawMessage,0,n)
			presizedNativeDescribeMA4892.Add(1)
		}
	}
	w.item.Body = append(w.item.Body, body...)'''.lstrip("\t"))
s=s[:i]+m+s[j:]
i=s.index("func writeCompactSyncDescribe(")
j=s.index("\n// rootRef",i)
m=s[i:j]
m=once(m,'w.Header().Set("Content-Type", "application/json")','''if _,ok:=w.(*nativeBatchWriter);ok {emittedNativeCompactMA4892.Add(1)}
	w.Header().Set("Content-Type", "application/json")''')
s=s[:i]+m+s[j:]
s+="""

var compactNativeCaptureMA4892 atomic.Int32
var presizedNativeDescribeMA4892, emittedNativeCompactMA4892 atomic.Int64
"""
b.write_text(s)
