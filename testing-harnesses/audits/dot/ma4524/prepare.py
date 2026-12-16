from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
needle="func unmarshalRep(b []byte, lim repLimits) (*repObject, error) {"
assert s.count(needle)==1
s=s.replace(needle,"var ma4524DisableIndex bool\n\n"+needle,1)
needle="if rep.Kind == repKindConcat && len(rep.Members) >= 256 {"
assert s.count(needle)==1
s=s.replace(needle,"if !ma4524DisableIndex && rep.Kind == repKindConcat && len(rep.Members) >= 256 {",1)
b.write_text(s)
