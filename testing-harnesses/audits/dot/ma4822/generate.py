from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4822-inventory-") as d:
    trial=Path(d)/"trial.go"
    subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma4816/generate.py"),str(a),str(trial)],check=True)
    s=trial.read_text()
q="var restoreCompactInventoryMA4816 bool"
assert s.count(q)==1
s=s.replace(q,"""// Compact only wide restore inventory responses. Keep the existing
// buffered response reader and exact same bytes for the stock fallback.
const restoreCompactInventoryMin = 64 << 10""")
q="if restoreCompactInventoryMA4816 {"
assert s.count(q)==1
s=s.replace(q,"if len(body) >= restoreCompactInventoryMin {").replace("MA4816","")
b.write_text(s)
