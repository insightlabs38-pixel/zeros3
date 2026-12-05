"""Release parse triplet capacity at frame boundaries, not alongside the parser."""
from pathlib import Path
import sys
from variants import change
p=Path(sys.argv[1])
s=change(p.read_text(), 'p.skel.Frames = append(p.skel.Frames, f)\n\treturn nil', 'p.skel.Frames = append(p.skel.Frames, f)\n\tp.trip = nil // do not carry triplet capacity into the next frame\n\treturn nil')
p.write_text(s)
