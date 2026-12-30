import pathlib,hashlib,json,sys
root=pathlib.Path(sys.argv[1]);keys=sorted(p.relative_to(root).as_posix().encode()for p in root.rglob('*')if p.is_file()and p.suffix in('.go','.s'));boundary=hashlib.sha256(b'dots-local-projection-occupancy-v1').digest();seen={};cohorts=[]
for ns in range(16):
 for k in keys:
  # Controlled namespace multiplicity using actual source key geometry; not a real observed trace.
  name=str(ns).encode()+b'/'+k;v=int.from_bytes(hashlib.sha256(b'zeros3/projection/key/v1\x00'+boundary+name).digest()[:2],'big');seen.setdefault(v,None)
  if len(seen) in (4096,8192,12288,16384,20480,24576,32768,40960,49152,57344) and (not cohorts or cohorts[-1]['rows']!=len(seen)):cohorts.append({'rows':len(seen),'leaves':sorted(seen)})
 if len(seen)>=57344:break
cohorts.append({'rows':65536,'leaves':list(range(65536))});cohorts.extend([{'rows':n,'leaves':list(range(n))}for n in (32768,8192,0)])
print(json.dumps(cohorts,separators=(',',':')))
