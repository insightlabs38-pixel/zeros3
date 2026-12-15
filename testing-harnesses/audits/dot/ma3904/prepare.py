from pathlib import Path
import subprocess,sys
a,b,c=map(Path,sys.argv[1:])
donor=b.with_suffix('.3904.donor')
normal=b.with_suffix('.3904.formatted')
subprocess.run([sys.executable,'ma3866/prepare.py',str(a),str(donor),'ma3866/trace-body.inc'],check=True)
normal.write_bytes(subprocess.check_output(['gofmt',str(donor)]))
subprocess.run([sys.executable,'ma3886/prepare.py',str(normal),str(b)],check=True)
s=b.read_text().replace('MA3886','MA3904')
x='func TestMA3904PackedSourceTrace(t *testing.T) {'
assert s.count(x)==1
s=s.replace(x,'''var ma3904Physical bool
func TestMA3904PackedSourceTrace(t *testing.T) {
    defer func(){ma3904Physical=false}()
    for _,v:=range []bool{false,true} {
        ma3904Physical=v
        t.Run(fmt.Sprint(v),ma3904Replay)
    }
}
func ma3904Replay(t *testing.T) {''')
s=s.replace('MA3904 trace family=%s','MA3904 trace physical-sort=%t family=%s').replace('strings.Join(q, ","))','strings.Join(q, ","))')
s=s.replace('loose=%d %s", family,','loose=%d %s", ma3904Physical, family,')
s=s.replace('MA3904 native family=%s','MA3904 native physical-sort=%t family=%s').replace('physical=%d",\n                         family,','physical=%d",\n                         ma3904Physical,family,')
assert 'ma3904Physical,family,warm,shape' in s
# Physical reorder can move verified records into an earlier window but the
# fixture still requires exact reconciliation of bytes and every emitted clip.
b.write_text(s);donor.unlink();normal.unlink()
