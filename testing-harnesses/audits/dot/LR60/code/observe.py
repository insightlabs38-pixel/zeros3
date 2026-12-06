from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='			streams[ref.Stream] = append(streams[ref.Stream], ref.Bytes...)'
assert s.count(old)==2
s=s.replace(old,'			if lr60Observe != nil { lr60Observe(rep.Stats.Comps, int(ref.Stream), len(ref.Bytes)) }\n'+old)
Path(sys.argv[2]).write_text(s)
