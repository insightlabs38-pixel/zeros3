"""Compact authenticated source-bound miniSEED3 directory model."""
import pathlib,sys,json,struct,hashlib,zlib,importlib.util
root=pathlib.Path(__file__).parents[1];spec=importlib.util.spec_from_file_location('p',root/'4326/reference.py');p=importlib.util.module_from_spec(spec);spec.loader.exec_module(p)
sha=lambda b:hashlib.sha256(b).hexdigest()
def var(v):
 assert v>=0;b=bytearray()
 while v>=128:b.append(v&127|128);v>>=7
 b.append(v);return bytes(b)
class Reader:
 def __init__(self,b):self.b=b;self.at=0
 def take(self,n):assert n<=len(self.b)-self.at;o=self.b[self.at:self.at+n];self.at+=n;return o
 def var(self):
  v=0;j=0
  while True:
   x=self.take(1)[0];v|=(x&127)<<j
   if not x&128:return v
   j+=7;assert j<70
def encode(f,triple):
 rows=f['records'];sids=sorted({r['sid'] for r in rows});rates=sorted({r['rateBits'] for r in rows})
 out=bytearray(b'MSI1'+bytes([int(triple)])+bytes.fromhex(f['sourceSHA'])+var(f['bytes'])+var(len(rows))+var(len(sids)))
 for sid in sids:b=sid.encode('ascii');out+=var(len(b))+b
 out+=var(len(rates))
 for rate in rates:out+=bytes.fromhex(rate)
 pos=0
 for r in rows:
    assert r['offset']==pos;pos+=r['size']
    out+=var(r['size'])+var(sids.index(r['sid']))+var(r['extraBytes'])+var(rates.index(r['rateBits']))+var(r['samples'])
    out+=struct.pack('<BBBHHBBBI',r['flags'],r['encoding'],r['pub'],r['year'],r['doy'],r['hour'],r['minute'],r['second'],r['nanos'])
    out+=struct.pack('<I',r['crc'])+bytes.fromhex(r['recordSHA'])
    if triple:out+=bytes.fromhex(r['extraSHA'])+bytes.fromhex(r['payloadSHA'])
 assert pos==f['bytes']
 return bytes(out)
def decode(b):
 r=Reader(b);assert r.take(4)==b'MSI1';triple=r.take(1)[0];source=r.take(32).hex();size,n,ns=r.var(),r.var(),r.var();sids=[r.take(r.var()).decode('ascii') for _ in range(ns)]
 nr=r.var();rates=[r.take(8).hex() for _ in range(nr)];rows=[];pos=0
 for _ in range(n):
    length,sid,extra,rate,samples=r.var(),sids[r.var()],r.var(),rates[r.var()],r.var()
    flags,encoding,pub,y,d,h,m,s,ns=struct.unpack('<BBBHHBBBI',r.take(14))
    crc,=struct.unpack('<I',r.take(4));recordSHA=r.take(32).hex();extraOffset=pos+40+len(sid);payloadOffset=extraOffset+extra;payload=length-(payloadOffset-pos);assert payload>=0
    v=dict(offset=pos,size=length,recordSHA=recordSHA,flags=flags,nanos=ns,year=y,doy=d,hour=h,minute=m,second=s,encoding=encoding,rateBits=rate,samples=samples,crc=crc,pub=pub,sid=sid,sidBytes=len(sid),extraOffset=extraOffset,extraBytes=extra,payloadOffset=payloadOffset,payloadBytes=payload)
    if triple:v['extraSHA']=r.take(32).hex();v['payloadSHA']=r.take(32).hex()
    rows.append(v);pos+=length
 assert pos==size and r.at==len(b);return source,size,rows
def main():
 base=pathlib.Path(sys.argv[1]);data=json.loads(pathlib.Path(sys.argv[2]).read_text());out=[]
 for f in data['rows']:
    src=(base/f['file']).read_bytes();assert sha(src)==f['sourceSHA']
    normal=json.dumps(f,separators=(',',':'),sort_keys=True).encode()
    sizes=dict(file=f['file'],sourceBytes=len(src),records=len(f['records']),jsonBytes=len(normal),jsonZlib=len(zlib.compress(normal,3)))
    for triple in (False,True):
        code=encode(f,triple);source,size,rows=decode(code);assert source==sha(src) and size==len(src)
        for v,actual in zip(rows,f['records']):
            assert all(v[k]==actual[k] for k in v)
            rec=src[v['offset']:v['offset']+v['size']];assert sha(rec)==v['recordSHA']
            # Exact source record digest and original CRC check derive payload
            # and extra identities, no separate digest weakening.
            scanned,h,body=next(p.records(rec));assert scanned['recordSHA']==actual['recordSHA'] and sha(h)==actual['extraSHA'] and sha(body)==actual['payloadSHA']
        key='triple' if triple else 'recordOnly';sizes[key]=len(code);sizes[key+'Zlib']=len(zlib.compress(code,3));sizes[key+'SHA']=sha(code)
    out.append(sizes)
 print(json.dumps(dict(rows=out,**{k:sum(r[k] for r in out) for k in ('records','sourceBytes','jsonBytes','jsonZlib','triple','tripleZlib','recordOnly','recordOnlyZlib')}),separators=(',',':')))
if __name__=='__main__':main()
