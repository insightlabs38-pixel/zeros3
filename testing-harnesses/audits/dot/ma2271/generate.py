from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2266/generate.py',str(p)],check=True)
s=p.read_text()
old='func ma2266Probe(w []byte,tile int)bool{'
assert s.count(old)==1
s=s.replace(old,'''var ma2271GateTime,ma2271KernelTime atomic.Int64

'''+old+'''
 began:=time.Now()
 defer func(){ma2271GateTime.Add(time.Since(began).Nanoseconds())}()
''')
old='func (a *authSketch) addFullWindows(w []byte){'
assert s.count(old)==1
s=s.replace(old,old+'''
 began:=time.Now()
 defer func(){ma2271KernelTime.Add(time.Since(began).Nanoseconds())}()
''')
p.write_text(s)
