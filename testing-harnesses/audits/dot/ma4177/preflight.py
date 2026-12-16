from pathlib import Path
import subprocess
import sys
import tempfile

gofmt=sys.argv[1]
with tempfile.TemporaryDirectory() as d:
    out=Path(d)/"typed.go"
    dst=Path(d)/"flatten.go"
    subprocess.run(["python3","ma4148/probe.py","ma4118/ma4118_test.go",str(out)],check=True)
    subprocess.run([gofmt,"-w",str(out)],check=True)
    subprocess.run(["python3","ma4166/probe.py",str(out),str(dst)],check=True)
    subprocess.run([gofmt,"-w",str(dst)],check=True)
    assert "func TestMA4166FlattenRetiredBase(" in dst.read_text()
print("exact source-generation chain now reaches normalized native test")
