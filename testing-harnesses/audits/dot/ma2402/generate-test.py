from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text().replace('MA2394','MA2402').replace('ma2394','ma2402').replace('WindowedResidentSlots','WindowedAdaptiveSlots')
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a));s=s.replace(a,b)
sub('ma2402Packed = mode == 1','ma2402Mode=mode')
sub('[]string{"24", "96"}','[]string{"24","36","96"}')
sub('for rep := range 3 {','reps:=2; if limit=="36"{reps=3}; for rep := range reps {')
sub('for arm := range 2 {','for arm := range 4 {')
sub('mode := (rep + arm) % 2','mode := (rep + arm) % 4')
sub('pooled=%d applied=%d",','pooled=%d applied=%d compact=%d plain=%d",')
sub('st.PeakBytes, rep.Applied)','st.PeakBytes, rep.Applied,ma2402PackedBuilds.Load(),ma2402PlainBuilds.Load())')
Path(sys.argv[2]).write_text(s)
