from pathlib import Path
import subprocess,sys,tempfile

a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4894-native-small-coalescing-") as work:
    temp=Path(work)/"native.go"
    prior=Path(__file__).resolve().parent.parent/"ma4886/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(temp)],check=True)
    s=temp.read_text()

def once(v,old,new):
    assert v.count(old)==1,old
    return v.replace(old,new)

i=s.index("func writeNativeDescribeEnvelope(")
j=s.index("\nconst (\n\tnativeStreamHeader",i)
m=s[i:j]
m=once(m,'n := len(h) + len("]}") + max(len(items)-1, 0)','''n := len(h) + len("]}") + max(len(items)-1, 0)
	largest := 0''')
m=once(m,'len(data(item.Body)) + len("}")','''len(data(item.Body)) + len("}")
		largest = max(largest, len(item.Body))''')
m=once(m,"w.WriteHeader(http.StatusOK)\n\twrite :=","""w.WriteHeader(http.StatusOK)
	// A wide envelope of tiny bodies otherwise issues three Write calls
	// per item. Avoid the extra copy on a handful of already-large bodies.
	var dst io.Writer = w
	var group *bufio.Writer
	if len(items) >= 64 && largest <= 4<<10 {
		group = bufio.NewWriterSize(w, 32<<10)
		dst = group
	}
	write :=""")
m=once(m,"n, err := w.Write(b)","n, err := dst.Write(b)")
m=once(m,'_ = write([]byte("]}"))','''if write([]byte("]}")) && group != nil {
		_ = group.Flush()
	}''')
b.write_text(s[:i]+m+s[j:])
