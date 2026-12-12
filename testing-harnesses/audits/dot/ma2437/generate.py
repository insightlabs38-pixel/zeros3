from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) ListMultipartUploads(')
b=s.index('// multipartETag',a)
x=s[a:b]
assert x.count('cp := prefix + remainder[:idx+len(delimiter)]')==1
x=x.replace('func (s *Store) ListMultipartUploads(', 'func (s *Store) ma2437SliceMultipartUploads(',1)
x=x.replace('cp := prefix + remainder[:idx+len(delimiter)]','cp := up.key[:len(prefix)+idx+len(delimiter)]')
x=x.replace('if !ma2417Modern.Load() {\n\t\treturn s.ma2417StockMultipartUploads(bucket, prefix, delimiter, keyMarker, uploadIDMarker, maxUploads)\n\t}\n','')
Path(sys.argv[2]).write_text('package main\nimport ("cmp"; "slices"; "strings")\n\n'+x)
