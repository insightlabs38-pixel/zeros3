from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2389','MA2394').replace('ma2389','ma2394').replace('WindowedEnvelopeQuota','WindowedResidentSlots')
assert s.count('ma2394Mode.Store(uint32(mode))')==1
s=s.replace('ma2394Mode.Store(uint32(mode))','ma2394Packed=mode==1')
s=s.replace('for arm := range 4','for arm := range 2').replace('(rep + arm) % 4','(rep + arm) % 2')
s=s.replace('collection timing changed authority bytes','compact slot layout changed authority bytes')
Path(sys.argv[2]).write_text(s)
