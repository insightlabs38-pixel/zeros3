from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
lo=s.index('func carReadRange(');hi=s.index('// encodeCAR analyses',lo)
p=s[lo:hi]
x='var pre, idx []byte'
assert p.count(x)==1
p=p.replace(x,'var pre []byte')
x='\t\tidx = rep.indexBytesOrRebuilt()\n'
assert p.count(x)==1
p=p.replace(x,'')
x='''		if err := emit(idx); err != nil {
			return err
		}'''
assert p.count(x)==1
p=p.replace(x,'''		if rep.v2 && pos < end {
			if err := emit(rep.indexBytesOrRebuilt()); err != nil {
				return err
			}
		}''')
b.write_text(s[:lo]+p+s[hi:])
