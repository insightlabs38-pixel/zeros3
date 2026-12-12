from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2257/generate.py',str(p)],check=True)
s=p.read_text()
old='func (r *authSimilaritySketchReader) ReadAt(p []byte, off int64) (int, error) {'
assert s.count(old)==1
s=s.replace(old,'''var ma2262Reads,ma2262Bytes,ma2262ReadNanos atomic.Int64

'''+old+'''
 started:=time.Now()
 defer func(){
  ma2262Reads.Add(1);ma2262Bytes.Add(int64(len(p)));ma2262ReadNanos.Add(time.Since(started).Nanoseconds())
 }()
''')
p.write_text(s)
