from pathlib import Path
import subprocess, sys, tempfile

a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4884-batch-holdout-") as work:
    f=Path(work)/"trial.go"
    subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma4882/generate.py"),str(a),str(f)],check=True)
    s=f.read_text()
def once(text,old,new):
    assert text.count(old)==1,old
    return text.replace(old,new)

s=once(s,"len(cap.item.Body)==0 && len(data)<=maxNativeBatchBytes",
    "len(cap.item.Body)==0 && len(data)>=32<<10 && len(data)<=maxNativeBatchBytes")
m="	if nativeBatchTrialMA4882.Load()&2==0 {"
s=once(s,m,"""	bodySize:=0
	for _,item:=range reply.Items { bodySize+=len(item.Body) }
	if nativeBatchTrialMA4882.Load()&2==0 || bodySize<128<<10 {""")
i=s.index("func writeMA4882BatchEnvelope")
m=s[i:]
m=once(m,'\n\tw.Header().Set("Content-Type","application/json")\n\tw.Header().Set',
    '\n\tma4884StreamCount.Add(1)\n\tw.Header().Set("Content-Type","application/json")\n\tw.Header().Set')
s=s[:i]+m
s=once(s, 'if !write(h) || !write(bodyBytes(item.Body)) || !write([]byte("}")) {return}',
 """if !write(h){return}
 body:=bodyBytes(item.Body)
 for len(body)>0 {
   n:=min(len(body),32<<10)
   if !write(body[:n]){return}
   body=body[n:]
 }
 if !write([]byte("}")){return}""")
s=once(s,"cap.item.Body=data","ma4884AdoptCount.Add(1)\n\t\tcap.item.Body=data")
s+="\nvar ma4884StreamCount, ma4884AdoptCount atomic.Int64\n"
b.write_text(s)
