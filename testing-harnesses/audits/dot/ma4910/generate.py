# Transform only the established pristine-owner function and append helpers.
from pathlib import Path
import re
import sys
owner,dst,probe=map(Path,sys.argv[1:])
s=owner.read_text()
fixture=probe.read_text()
a=fixture.index("func useNativeCommitSizingMA4908")
b=fixture.index('\n"""',a)
helpers=fixture[a:b].replace("MA4908","")
assert helpers.count("func ")==2
assert 'if items==nil' in helpers
# Match the finalized dynamic version-width expression in the MA4908 probe.
helpers=helpers.replace('if items==nil {return len(`{"version":3,"items":null}`),true}', 'if items==nil {return len(`{"version":`)+len(strconv.Itoa(nativeBatchVersion))+len(`,"items":null}`),true}')
i=s.index("func planNativeReplWindow")
j=s.index("// runNativeReplWindow",i)
m=s[i:j]
old="""	control, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
	if err != nil {
		return err
	}
	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}"""
assert m.count(old)==1
m=m.replace(old,"""	n, accounted := 0, false
	if useNativeCommitSizing(w.commits) {
		n, accounted = exactNativeCommitEnvelope(w.commits)
	}
	if !accounted {
		control, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
		if err != nil {
			return err
		}
		n = len(control)
	}
	if n > maxNativeBatchBytes {
		return errNativeBatchSize
	}""")
assert not re.search(r"func (useNativeCommitSizing|exactNativeCommitEnvelope)\(",s)
s=s[:i]+m+s[j:]
k=s.index("func planNativeReplWindow")
dst.write_text(s[:k]+helpers+"\n\n"+s[k:])
