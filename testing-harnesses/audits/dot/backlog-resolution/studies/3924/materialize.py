from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text()
i=old.index('// TreeDiff is what differs between two generations')
api=subprocess.check_output(['gofmt'],input=('package main\n\n'+p.joinpath('alias.go.txt').read_text()).encode()).decode().split('package main\n',1)[1]
new=old[:i]+api+'\n'+old[i:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
