from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();i=s.index('func readRecoveryPlan(');j=s.index('\n}\n',i)+2;f=s[i:j]
a='''	if err := dec.Decode(p); err != nil {
		return nil, recErr("%s: %v", name, err)
	}'''
b=a+'''
    var trailing json.RawMessage
    if err:=dec.Decode(&trailing);err!=io.EOF {
        return nil,recErr("%s: trailing data after the plan",name)
    }'''
assert f.count(a)==1
Path(sys.argv[2]).write_text(s[:i]+f.replace(a,b,1)+s[j:])
Path(sys.argv[3]).write_text('package main\nimport("os";"io";"encoding/json";"bytes")\n'+f.replace('readRecoveryPlan(', 'stockReadRecoveryPlan2413(',1)+'\n')
