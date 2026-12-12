from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func boundedMultipartPartPage(')
b=s.index('// AbortMultipartUpload',a)
x=s[a:b]
assert x.count('for w, m := range present {')==1
x=x.replace('func boundedMultipartPartPage(', 'func ma2425TailMultipartPartPage(')
x=x.replace('for w, m := range present {','start := first / 64\n\tfor w, m := range present[start:] {\n\t\tw += start')
Path(sys.argv[2]).write_text('package main\nimport "math/bits"\n\n'+x)
