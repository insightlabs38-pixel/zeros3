from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ListMultipartUploads(')
b=s.index('// multipartETag',a)
x=s[a:b]
old='cp := prefix + remainder[:idx+len(delimiter)]'
assert x.count(old)==1
new='cp := up.key[:len(prefix)+idx+len(delimiter)]'
p.write_text(s[:a]+x.replace(old,new)+s[b:])
Path(sys.argv[2]).write_text('package main\nimport ("sort";"strings")\n'+x.replace('ListMultipartUploads(', 'ma2443StockMultipartUploads(',1))
