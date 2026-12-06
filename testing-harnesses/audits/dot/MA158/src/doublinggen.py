#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
for n in (16,32,64):
 code=s.split('package main\n',1)[1]
 code=code.replace('lzrcHistory158',f'lzrcHistoryDouble{n}158').replace('lzrcVirtualCopy158',f'lzrcVirtualCopyDouble{n}158').replace('lzrcVirtual158',f'lzrcVirtualDouble{n}158')
 old='''for i := range n {
		out[pos+i] = out[pos-dist+i]
	}'''
 assert code.count(old)==1
 code=code.replace(old,f'''if n < {n} || dist <= 0 {{
		for i:=range n{{out[pos+i]=out[pos-dist+i]}}
		return
	}}
	copy(out[pos:pos+dist],out[pos-dist:pos])
	for done:=dist;done<n;{{
		take:=min(done,n-done)
		copy(out[pos+done:pos+done+take],out[pos:pos+take])
		done+=take
	}}''')
 print(code)
