from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text()
a='''// remoteOffload uploads the selected local cold packs'''
assert s.count(a)==1
s=s.replace(a,'''var recordCohorts646 func([][]offloadMember)

'''+a)
a='''	groups := planRemoteObjects(cands, opt)
	var planned int64'''
b='''	groups := planRemoteObjects(cands, opt)
	if recordCohorts646 != nil {recordCohorts646(groups)}
	var planned int64'''
assert s.count(a)==1
Path(argv[2]).write_text(s.replace(a,b))
