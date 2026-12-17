from pathlib import Path
import sys,subprocess,tempfile

a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4890-small-fanout-") as work:
    engine=Path(work)/"test.go"
    prior=Path(__file__).resolve().parent.parent/"ma4886/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(engine)],check=True)
    s=engine.read_text()
i=s.index("case nativeBatchDescribe:",s.index("func (srv *Server) handleNativeBatch("))
j=s.index("case nativeBatchNegotiate:",i)
m=s[i:j]
key="""		if initialBudget-budget >= 128<<10 && writeNativeDescribeEnvelope(w, reply.Items) {
			return
		}
		writeSyncJSON(w, http.StatusOK, reply)"""
assert m.count(key)==1
m=m.replace(key,"""		trialNativeEnvelopeMA4890(w, reply, initialBudget-budget)""")
s=s[:i]+m+s[j:]
i=s.index("func writeNativeDescribeEnvelope")
j=s.index("\nconst (\n\tnativeStreamHeader",i)
m=s[i:j]
line="\tw.WriteHeader(http.StatusOK)"
assert m.count(line)==1
m=m.replace(line, """	fanoutStreamsMA4890.Add(1)
	if _, ok := w.(nativeGroupedWriterMA4890); ok { fanoutGroupsMA4890.Add(1) }
	w.WriteHeader(http.StatusOK)""")
s=s[:i]+m+s[j:]
assert '"bufio"' in s and '"sync/atomic"' in s
s+="""

var nativeFanoutMA4890 atomic.Int32
var fanoutStreamsMA4890, fanoutGroupsMA4890, fanoutWritesMA4890 atomic.Int64

type nativeCountWriterMA4890 struct { http.ResponseWriter }
func (w nativeCountWriterMA4890) Write(p []byte)(int,error) {
	fanoutWritesMA4890.Add(1)
	return w.ResponseWriter.Write(p)
}
type nativeGroupedWriterMA4890 struct { http.ResponseWriter; out *bufio.Writer }
func (w nativeGroupedWriterMA4890) Write(p []byte)(int,error) { return w.out.Write(p) }

func trialNativeEnvelopeMA4890(w http.ResponseWriter, reply nativeBatchEnvelope[nativeBatchItem], used int) {
	counted:=nativeCountWriterMA4890{w}
	arm:=nativeFanoutMA4890.Load()
	if arm!=0 && used>=128<<10 {
		if arm==1 {
			if writeNativeDescribeEnvelope(counted, reply.Items) {
				return
			}
		} else {
			grouped:=nativeGroupedWriterMA4890{w,bufio.NewWriterSize(counted,32<<10)}
			if writeNativeDescribeEnvelope(grouped, reply.Items) {
				_=grouped.out.Flush()
				return
			}
		}
	}
	body,err:=json.Marshal(reply)
	if err!=nil {w.WriteHeader(http.StatusInternalServerError);return}
	w.Header().Set("Content-Type","application/json")
	w.Header().Set("Content-Length",strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_,_=counted.Write(body)
}
"""
b.write_text(s)
