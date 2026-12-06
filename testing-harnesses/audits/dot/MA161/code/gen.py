#!/usr/bin/env python3
import sys
from pathlib import Path
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in ('base','last','batch')
i=s.index('func checkPageRows159(')
j=s.index('\nfunc (g *nsGen) tables()',i)
f=s[i:j]
def swap(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b)
if mode!='base':
 swap('rows, failed := 0, 0','rows, failed := 0, 0\n\tvar recent string\n\thave:=false')
if mode=='last':
 swap('buckets[string(key[:sep])]++','''if !have || string(key[:sep])!=recent{
				recent=string(key[:sep])
				have=true
			}
			buckets[recent]++''')
if mode=='batch':
 swap('have:=false','have:=false\n\tvar count int')
 swap('buckets[string(key[:sep])]++','''if !have || string(key[:sep])!=recent{
				if have{buckets[recent]+=count}
				recent=string(key[:sep])
				have=true
				count=0
			}
			count++''')
 swap('return rows, nil','if have{buckets[recent]+=count}\n\treturn rows, nil')
if len(sys.argv)>3 and sys.argv[3]=='study':
 print(f.replace('func checkPageRows159(', 'func rows'+mode+'161('))
else:
 sys.stdout.write(s[:i]+f+s[j:])
