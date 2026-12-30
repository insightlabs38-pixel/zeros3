import pathlib,sys,json,struct,hashlib,collections
import pymseed
sha=lambda b:hashlib.sha256(b).hexdigest()
def decode(payload,enc,order,n):
 words=struct.unpack_from(('>' if order==1 else '<')+str(n)+'H',payload);gain=collections.Counter();a=[]
 for w in words:
    if enc==16:
        k=w>>14;v=(w&16383)-8191;value=v*(1<<(0,2,4,7)[k]);gain[k]+=1
    elif enc==30:
        k=w>>12;assert k<=10;v=w&4095;v=v-4096 if v>=2048 else v
        value=v*(1<<(10-k));gain[k]+=1
    elif enc==14:
        k=w>>12;value=((w&4095)-2048)/(1<<k);gain[k]+=1
    elif enc==32:
        value=w-65536 if w>=32768 else w
    else:raise ValueError(enc)
    a.append(value)
 fmt='f' if enc==14 else 'i'
 return struct.pack('<'+fmt*len(a),*a),gain
def main():
 base=pathlib.Path(sys.argv[1]);x=json.loads(pathlib.Path(sys.argv[2]).read_text());out=[]
 for f in x['rows']:
    if not any(r['encoding'] in (14,16,30,32) for r in f['records']):continue
    p=base/f['file'];src=p.read_bytes();assert sha(src)==f['sourceSHA']
    with pymseed.MS3RecordReader(p,unpack_data=True) as rdr:
        for i,e in enumerate(rdr):
            r=f['records'][i];pos=r['offset']+r['dataOffset'];body=src[pos:r['offset']+r['size']];assert sha(body)==r['payloadSHA']
            raw,gain=decode(body,r['encoding'],r['payloadOrder'],r['samples'])
            assert raw==e.np_datasamples.astype('<f4' if r['encoding']==14 else '<i4').tobytes()
            out.append(dict(file=f['file'],record=i,encoding=r['encoding'],samples=r['samples'],order=r['payloadOrder'],payloadSHA=sha(body),rawSHA=sha(raw),rawBytes=len(raw),gain=dict(gain)))
 print(json.dumps(out,separators=(',',':')))
if __name__=='__main__':main()
