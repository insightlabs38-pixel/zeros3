#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
i=s.index('var packDicts = struct {')
j=s.index('\ntype packDictKey',i)
a=s.index('func (st *packState) dictFor(',j)
b=s.index('\n// readNativeDict',a)
var=s[i:j];fn=s[a:b]
def sub(inp,x,y,n=1):
 assert inp.count(x)==n,(inp.count(x),x)
 return inp.replace(x,y)
var=var.replace('map[packDictKey]packDictValue','map[packDictKey]*packDictWarm158')
var=sub(var,'sync.Mutex','sync.Mutex\n\thot atomic.Pointer[packDictWarm158]')
var+='\ntype packDictWarm158 struct { k packDictKey; d packDictValue }\n'
fn=sub(fn,'packDicts.Lock()\n\t\td, ok := packDicts.m[k]\n\t\tpackDicts.Unlock()\n\t\tif ok {\n\t\t\treturn d, nil\n\t\t}',
'''if hit:=packDicts.hot.Load();hit!=nil&&hit.k==k{return hit.d,nil}
		packDicts.Lock()
		if hit:=packDicts.m[k];hit!=nil {
			packDicts.hot.Store(hit)
			packDicts.Unlock()
			return hit.d,nil
		}
		packDicts.Unlock()
		var d packDictValue''')
fn=sub(fn,'if d, ok := packDicts.m[k]; ok {\n\t\t\tpackDicts.Unlock()\n\t\t\treturn d, nil\n\t\t}',
'''if hit:=packDicts.m[k];hit!=nil {
			packDicts.hot.Store(hit)
			packDicts.Unlock()
			return hit.d,nil
		}''')
fn=sub(fn,'delete(packDicts.m, packDicts.order[0])','''victim:=packDicts.order[0]
				if hit:=packDicts.hot.Load();hit!=nil&&hit.k==victim {packDicts.hot.Store(nil)}
				delete(packDicts.m,victim)''')
fn=sub(fn,'packDicts.m[k], packDicts.order = d, append(packDicts.order, k)',
'''win:= &packDictWarm158{k,d}
			packDicts.m[k], packDicts.order = win, append(packDicts.order, k)
			packDicts.hot.Store(win)''')
out='package main\nimport ("sync";"sync/atomic";"fmt")\n'+var.replace('packDicts','packDictsHot158')+fn.replace('packDicts','packDictsHot158').replace('dictFor(', 'dictForHot158(')
print(out.replace('packDictFlightKey157','packDictFlightKeyHot158').replace('packDictFlight157','packDictFlightHot158'))
