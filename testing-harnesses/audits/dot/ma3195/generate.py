from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3191/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
lo=s.index('var ma3191CachedReader')
hi=s.index('    src:=bytes.NewReader(p)',lo)
s=s[:lo]+'''// Reuse the DEFLATE workspace on warm plan-cache reads. Reset the input
// wrapper before putting the reader back so the cached compressed bytes
// are not kept alive by a pooled inflater.
var rgPlanInflaters sync.Pool

func rgPlanInflate(p []byte) ([]byte,error) {
'''+s[hi:]
s=s.replace('        ma3191ReadReused.Add(1)\n','').replace('ma3191Readers','rgPlanInflaters').replace('ma3191OpenPayload','rgPlanInflate')
assert 'ma3191' not in s
b.write_text(s)
