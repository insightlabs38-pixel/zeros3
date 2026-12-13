from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (rs *locRunSet) bind(files')
b=s.index('// build derives runs',a)
bind=s[a:b].replace(') bind(files',') ma2855Bind(files',1)
i=bind.index('\tbyKey :=')
j=bind.index('\tvar runs',i)
k=bind.index('\ttype acct',j)
bind=bind[:i]+bind[j:k]+'''	if len(runs) == 0 {
		if len(files) == 0 {
			return &packState{}, nil, nil
		}
		return &packState{}, slices.Clone(files), nil
	}
'''+bind[i:j]+bind[k:]
a=s.index('func (rs *locRunSet) loadState(files')
z=s.index('// pruneManifest makes',a)
load=s[a:z].replace(') loadState(files',') ma2855LoadState(files',1).replace('rs.bind(files)','rs.ma2855Bind(files)')
Path(sys.argv[2]).write_text(s[:b]+bind+load+s[b:])
