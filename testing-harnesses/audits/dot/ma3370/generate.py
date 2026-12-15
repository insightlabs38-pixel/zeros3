"""Lab: allow cheap repeated age-proof misses to consume the per-plan budget."""
from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
root=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(root/"ma3369/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
q="adaptive:=ma3369Adaptive.Load()"
assert s.count(q)==1
s=s.replace(q,"policy:=ma3370Policy.Load()\n    adaptive:=policy>=2")
q="""                if adaptive&&!ok&&seen>max(2,n/2){
                    streak++
                    if streak>=3 {cooldown=16}
                }else{streak=0}"""
assert s.count(q)==1
s=s.replace(q,"""                if policy==3 {
                    if !ok {
                        streak+=seen
                        if streak>=12{cooldown=16}
                    } else {streak=0}
                } else if adaptive&&!ok&&seen>max(2,n/2){
                    streak++
                    if streak>=3 {cooldown=16}
                }else{streak=0}""")
b.write_text(s+'\nvar ma3370Policy atomic.Int32\n')
