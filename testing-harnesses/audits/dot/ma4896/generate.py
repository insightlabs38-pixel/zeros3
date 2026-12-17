from pathlib import Path
import subprocess,sys,tempfile

a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4896-canonical-peer-carry-") as work:
    v1=Path(work)/"compact.go"
    output=Path(work)/"composed.go"
    root=Path(__file__).resolve().parent.parent
    subprocess.run([sys.executable,str(root/"ma4880/generate.py"),str(a),str(v1)],check=True)
    subprocess.run([sys.executable,str(root/"ma4894/generate.py"),str(v1),str(output)],check=True)
    s=output.read_text()

def once(v,old,new):
    assert v.count(old)==1,old
    return v.replace(old,new)

i=s.index("case nativeBatchDescribe:",s.index("func (srv *Server) handleNativeBatch("))
j=s.index("case nativeBatchNegotiate:",i)
m=once(s[i:j],'RawQuery: query.Encode()}}, false)','RawQuery: query.Encode()}}, true)')
s=s[:i]+m+s[j:]
i=s.index("func writeCompactSyncDescribe(")
j=s.index("\n// rootRef",i)
m=s[i:j]
m=once(m,'w.Header().Set("Content-Type", "application/json")','''// The internal native describe caller captures the full item after
	// this emitter determines its exact canonical length. Reserve only
	// when that length fits the writer's original limit.
	if capture, ok := w.(*nativeBatchWriter); ok && capture.item.Status == 0 &&
		capture.item.Body == nil && n <= maxNativeBatchBytes {
		capture.item.Body = make(json.RawMessage, 0, n)
	}
	w.Header().Set("Content-Type", "application/json")''')
b.write_text(s[:i]+m+s[j:])
