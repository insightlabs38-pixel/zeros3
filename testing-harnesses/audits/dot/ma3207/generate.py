from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);p=Path(__file__).resolve().parent.parent
subprocess.run([sys.executable,str(p/'ma3204/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
s=s.replace('var ma3204Point atomic.Bool\nvar ma3204InventoryRows atomic.Int64\n\n','')
s=s.replace('            ma3204InventoryRows.Add(int64(len(list)))','')
s=s.replace('s.authReachContext(&res,!ma3204Point.Load())','s.authReachContext(&res,false)')
s=s.replace('func (s *Store) authReachContext(res *reachabilityResult, inventory bool)', '''// Point operations only mark a known root's closure; full scans also
// need the store-wide inventory and group diagnostics for their reports.
func (s *Store) authReachContext(res *reachabilityResult, inventory bool)''')
assert 'ma3204' not in s
b.write_text(s)
