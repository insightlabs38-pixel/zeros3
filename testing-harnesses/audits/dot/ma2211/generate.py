from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,'ma2205/generate.py',str(p)],check=True)
s=p.read_text()
old='ma2205Kept.Add(int64(len(blk.lens)))'
assert s.count(old)==1
s=s.replace(old,'if loc.codec==packCodecNative {ma2211Native.Add(1)}\n  '+old)
p.write_text(s+'\nvar ma2211Native atomic.Int64\n')
