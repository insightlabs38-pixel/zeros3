import json, subprocess, sys
from pathlib import Path
q=Path("recovery-pack-audit/queue-inputs.json")
f=Path(sys.argv[1]); paths=list(dict.fromkeys(sys.argv[2:]))
d=json.loads(q.read_text())
for name in paths:
    if name not in ("STATE.md",str(q)):
        d["inputs"][name]={"blob":subprocess.check_output(["git","hash-object",name],text=True).strip(),"source":name}
q.write_text(json.dumps(d,separators=(",",":"),sort_keys=True)+"\n")
f.write_text("\n".join(dict.fromkeys(["STATE.md",str(q),*paths]))+"\n")
