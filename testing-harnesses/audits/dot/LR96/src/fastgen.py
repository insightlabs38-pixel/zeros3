#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text().split('package main\n',1)[1]
x=s.index('func lzrcVirtual158(')
v=s[x:]
print('package main\n')
for mode in ('Copy','Prev','Both'):
 a=v.replace('lzrcVirtual158', 'lzrcVirtualFast'+mode+'196')
 if mode in ('Copy','Both'):
  old='lzrcVirtualCopy158(dictionary, dst, pos-start, dist, int(n))'
  assert a.count(old)==1
  a=a.replace(old,'''nn, off := int(n), pos-dist
		place:=pos-start
		switch {
		case off>=start && dist>=nn:
			copy(dst[place:place+nn],dst[off-start:])
		case off<start && nn<=start-off:
			copy(dst[place:place+nn],dictionary[off:])
		default:
			lzrcVirtualCopy158(dictionary,dst,place,dist,nn)
		}''')
 if mode in ('Prev','Both'):
  old='''if pos > 0 {
				prev = uint32(lzrcHistory158(dictionary, dst, pos-1))
			}'''
  assert a.count(old)==1
  a=a.replace(old,'''if pos>start {
				prev=uint32(dst[pos-start-1])
			} else if start != 0 {
				prev=uint32(dictionary[start-1])
			}''')
 print(a)
