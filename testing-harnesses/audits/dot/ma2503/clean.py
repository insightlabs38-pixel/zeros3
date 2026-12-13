from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1]);subprocess.run([sys.executable,'ma2500/generate.py',str(p)],check=True)
s=p.read_text()
for a,b in [
 ('var ma2500HashOnly bool\nvar ma2500Hashed atomic.Uint64\n\n',''),
 ('\t\tma2500Hashed.Add(1)\n',''),
 ('s.decodeStoredSnapshotMode(data, notePage, !ma2500HashOnly)','s.decodeStoredSnapshotMode(data, notePage, false)'),
 ('ma2500PortableSnapshotSHA','snapshotPortableIdentityHash'),
]:
 assert a in s,a
 s=s.replace(a,b)
p.write_text(s)
