from pathlib import Path
import subprocess,sys,tempfile
a,b=map(Path,sys.argv[1:])
with tempfile.TemporaryDirectory(prefix="ma4828-show-") as d:
    src=Path(d)/"staged.go"
    subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma4824/generate.py"),str(a),str(src)],check=True)
    s=src.read_text()
old="if streamSnapshotShowMA4824 && len(d.Entries) >= 4096 {"
assert s.count(old)==1
s=s.replace(old,"if len(d.Entries) >= snapshotShowBoundedRows {")
old="var streamSnapshotShowMA4824 bool"
assert s.count(old)==1
s=s.replace(old,"// Leave small show responses on the single stock buffer.\nconst snapshotShowBoundedRows = 4096").replace("emitSnapshotRowsMA4824","emitSnapshotShowRows")
b.write_text(s)
