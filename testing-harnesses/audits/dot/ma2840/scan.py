#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
def fn(name):
    i=s.index('func '+name+'(')
    j=s.index('\n}\n',i)+3
    return s[i:j]
f=fn('readPackIndexIdentity')
f=f.replace('readPackIndexIdentity(', 'ma2840Identity(',1)
f=f.replace('version != packFormatVersion && version != packFormatV2','version != packFormatV2')
f=f.replace('string(ft[0:4]) != packFooterMagic','string(ft[0:4]) != "LABF"')
f=f.replace('if v := binary.LittleEndian.Uint16(ft[4:6]); v != version {','if v := binary.LittleEndian.Uint16(ft[4:6]); v != 0 {')
f=f.replace('if indexOff < packHeaderSize || indexOff > indexEnd {','if indexOff < packHeaderSize || indexOff+8 < indexOff || indexOff+8 > indexEnd {')
f=f.replace('indexLen := indexEnd - indexOff','''var marker [8]byte
	if _, err:=f.ReadAt(marker[:],int64(indexOff));err!=nil||string(marker[:])!="LABRAW40" {
		return identity,fmt.Errorf("lab marker: %v",err)
	}
	indexLen := indexEnd - (indexOff+8)''')
f=f.replace('packIndexEntrySize','40')
g=fn('scanPackLayout').replace('scanPackLayout(', 'ma2840Scan(',1).replace('readPackIndexIdentity(', 'ma2840Identity(',1)
g=g.replace('int64(indexOff), int64(indexLen)','int64(indexOff+8), int64(indexLen)').replace('packIndexEntrySize','40')
a1=g.index('\t\te.off =')
b1=g.index('\t\tif err := checkPackLengths',a1)
g=g[:a1]+'''		e.off = uint64(binary.LittleEndian.Uint32(buf[32:36]))
		e.stored = binary.LittleEndian.Uint32(buf[36:40])
		e.logical = e.stored
'''+g[b1:]
out='''package main
import("io"; "bufio"; "encoding/binary";"hash/crc32";"fmt";"errors")
'''+f+'\n'+g
Path(b).write_text(out)
