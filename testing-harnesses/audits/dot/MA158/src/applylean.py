#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
a=s.index('func (st *packState) dictFor(')
b=s.index('\n// readNativeDict',a)
fn=s[a:b]
mid=fn.index('\n\t\tflightKey :=')
split=fn[:mid]+'''
		return st.loadPackDict158(i,k,sha)
	}
}

// loadPackDict158 keeps proof and slow-path work outside the cache-hit
// closure. In particular the digest need not escape on a positive hit.
func (st *packState) loadPackDict158(i int32,k packDictKey,sha [32]byte)(packDictValue,error){
	var d packDictValue
'''+fn[mid:fn.rindex('\n\t}\n}')]+ '\n}\n'
sys.stdout.write(s[:a]+split+s[b:])
