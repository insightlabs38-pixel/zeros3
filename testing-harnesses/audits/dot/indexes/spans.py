import bisect,hashlib,pathlib,re,sys
def take(path):
 s=pathlib.Path(path).read_bytes()
 # Source-diff locator, not a semantic parser. Compare named top-level
 # functions only; comments and declarations outside are separate records.
 starts=list(re.finditer(rb'^func (?:\([^\n]*?\) )?([A-Za-z0-9_]+)\(',s,re.M))
 lines=[m.start() for m in re.finditer(b"\n",s)]
 seen={}
 for m in starts:
  one=s[m.start():m.end()]
  name=one.decode()
  j=s.find(b'\n}\n',m.end())
  if j<0:continue
  seen[name]=(bisect.bisect_left(lines,m.start())+1,hashlib.sha256(s[m.start():j+3]).hexdigest())
 return seen
old,fresh,audit,merged=(take(f) for f in sys.argv[1:5])
print('symbol\told_line\tdf51_line\tma621_line\tupstream_change\tstatus')
changed=[name for name in set(old)|set(fresh) if old.get(name,(0,None))[1]!=fresh.get(name,(0,None))[1]]
for name in sorted(changed,key=lambda x: (fresh.get(x,old.get(x,(0,None)))[0],x)):
 o,n,a,b=(row.get(name,(0,None)) for row in (old,fresh,audit,merged))
 status='unchanged-from-official-df51' if n[1]==b[1] else 'composed-check'
 if o[1] is None:change='added'
 elif n[1] is None:change='removed'
 else:change='changed'
 print('\t'.join(map(str,(name,o[0],n[0],b[0],change,status))))
