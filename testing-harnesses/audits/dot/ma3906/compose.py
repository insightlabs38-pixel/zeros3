from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(dir=b.parent) as t:
    src=a
    for i,stage in enumerate(('ma3856','ma3838','ma3864','ma3888')):
        dest=Path(t)/('src-%d.go'%i)
        subprocess.run([sys.executable,stage+'/generate.py',str(src),str(dest)],check=True)
        src=dest
    b.write_bytes(src.read_bytes())
