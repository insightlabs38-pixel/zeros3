from pathlib import Path
import subprocess,sys
p=Path(sys.argv[1])
subprocess.run([sys.executable,"ma1684/generate.py",str(p)],check=True)
s=p.read_text().replace('var ma1683Trial bool\n\n','').replace('var ma1684NoLeafPath bool\n\n','')
s=s.replace('if apply || !ma1683Trial {','if apply {')
s=s.replace('if !apply && ma1684NoLeafPath {walk=walkGCDryEntries}','if !apply {walk=walkGCDryEntries}')
assert 'ma1683Trial' not in s and 'ma1684NoLeafPath' not in s
s=s.replace('// and never follow a symlink. Keep the normal root/error edge behavior.','// and never follow a symlink. Keep the normal root/error edge behavior.')
p.write_text(s)
