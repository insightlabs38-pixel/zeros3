#!/usr/bin/env python3
import sys
from pathlib import Path
v=Path(sys.argv[1]).read_text().split('package main\n',1)[1]
print('package main\nimport "encoding/binary"\n')
for cap in (16,40):
 s=v.replace('lzrcHistory158',f'lzrcHistoryPeriodic{cap}').replace('lzrcVirtualCopy158',f'lzrcVirtualCopyPeriodic{cap}').replace('lzrcVirtual158',f'lzrcVirtualPeriodic{cap}')
 q='''for i := range n {
		out[pos+i] = out[pos-dist+i]
	}'''
 assert s.count(q)==1
 s=s.replace(q,f'''if n >= {cap} {{
		var word uint64
		switch dist {{
		case 1:
			word=uint64(out[pos-1])*0x0101010101010101
		case 2:
			word=uint64(binary.LittleEndian.Uint16(out[pos-2:pos]))*0x0001000100010001
		case 4:
			word=uint64(binary.LittleEndian.Uint32(out[pos-4:pos]))*0x0000000100000001
		case 8:
			word=binary.LittleEndian.Uint64(out[pos-8:pos])
		}}
		if dist==1||dist==2||dist==4||dist==8 {{
			for n>=8 {{
				binary.LittleEndian.PutUint64(out[pos:pos+8],word)
				pos+=8
				n-=8
			}}
			for i:=range n {{out[pos+i]=byte(word>>uint(8*i))}}
			return
		}}
	}}
	for i:=range n{{out[pos+i]=out[pos-dist+i]}}''')
 print(s)
