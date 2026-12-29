import re,json,sys,pathlib,hashlib
p,q=map(pathlib.Path,sys.argv[1:]);a,b=p.read_text(),q.read_text();pat=r'actual fixture=(\S+) mode=(\S+) wire=(\d+) descriptors=(\d+) structural=(\d+) openAlloc=(\d+) openMedianNS=(\d+) lookupMedianNS=(\d+) rangeNS=(\d+)\.\.(\d+)'
def parse(s):
 out={}
 for m in re.finditer(pat,s):
  n,mode,*v=m.groups();out[n,mode]=list(map(int,v))
 return out
x,y=parse(a),parse(b);assert x.keys()==y.keys() and x
for k,v in x.items():assert v[:3]==y[k][:3]
assert re.findall(r'structural fixture=(\S+) descriptors=(\d+) bytes=\[([^]]+)\]',a)==re.findall(r'structural fixture=(\S+) descriptors=(\d+) bytes=\[([^]]+)\]',b)
rows=[]
for k in sorted(x):
 n,mode=k;v=x[k];w=y[k];base=x[n,'stock'];base2=y[n,'stock'];rows.append(dict(fixture=n,mode=mode,wire=v[0],descriptors=v[1],structural=v[2],openAlloc=[v[3],w[3]],openRatio=[v[4]/base[4],w[4]/base2[4]],lookupRatio=[v[5]/base[5],w[5]/base2[5]]))
print(json.dumps(dict(firstSHA256=hashlib.sha256(p.read_bytes()).hexdigest(),secondSHA256=hashlib.sha256(q.read_bytes()).hexdigest(),structuralReplayExact=True,rows=rows),sort_keys=True,separators=(',',':')))
