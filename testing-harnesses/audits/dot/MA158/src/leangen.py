#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
i=s.index('var packDicts = struct {')
j=s.index('\ntype packDictKey',i)
a=s.index('func (st *packState) dictFor(',j)
b=s.index('\n// readNativeDict',a)
var=s[i:j]
fn=s[a:b]
mid=fn.index('\n\t\tflightKey :=')
split=fn[:mid] + '''
		return st.loadDictLean158(i,k,sha)
	}
}

func (st *packState) loadDictLean158(i int32,k packDictKey,sha [32]byte)(packDictValue,error){
	var d packDictValue
'''+fn[mid:fn.rindex('\n\t}\n}')]+'\n}'
out='package main\nimport ("sync";"fmt")\n'+var.replace('packDicts','packDictsLean158')+split.replace('packDicts','packDictsLean158').replace('dictFor(', 'dictForLean158(')
print(out.replace('packDictFlightKey157','packDictFlightKeyLean158').replace('packDictFlight157','packDictFlightLean158'))
