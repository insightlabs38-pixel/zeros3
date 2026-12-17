from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4872-isolate-json-") as d:
    f=Path(d)/"full.go"
    prior=Path(__file__).resolve().parent.parent/"ma4864/generate.py"
    subprocess.run([sys.executable,str(prior),str(a),str(f)],check=True)
    s=f.read_text()
def block(head):
    i=s.index(head);j=s.index("\n}\n",i)
    return s[i:j+3]
part=[block(h) for h in ("type chunkRef struct {","type syncChunkDescriptor struct {","type syncObjectDescriptor struct {",
        "func writeSyncJSON(","func writeDescriptorChunkViewMA4864(")]
b.write_text('package main\nimport ("encoding/json";"net/http";"sync/atomic")\nvar borrowDescriptorChunksMA4864 atomic.Bool\n'+'\n'.join(part))
