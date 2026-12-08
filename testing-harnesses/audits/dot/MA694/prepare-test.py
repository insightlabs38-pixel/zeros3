from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('MA693','MA694')
s=s.replace('var moves []int','var moves []int\n var superseded []string')
a='testPlanTouch692 = true'
assert s.count(a)==1
s=s.replace(a,a+'''
 testPlanPut694=func(p string){
  k:=filepath.Base(p)
  if active[k] {delete(active,k);superseded=append(superseded,k)}
 }
''')
s=s.replace('testPlanFinish693 = nil','testPlanFinish693 = nil\n testPlanPut694 = nil')
s=s.replace('removals=%v scoped=', 'removals=%v superseded=%v scoped=').replace('packed, moves, preScope.Reuse','packed, moves, superseded, preScope.Reuse')
Path(argv[2]).write_text(s)
