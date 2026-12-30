import pathlib,sys,json,struct,hashlib,importlib.util
import pymseed,numpy as np
root=pathlib.Path(__file__).parents[1]
spec=importlib.util.spec_from_file_location('steim',root/'4328/steim_reference.py');st=importlib.util.module_from_spec(spec);spec.loader.exec_module(st)
sha=lambda b:hashlib.sha256(b).hexdigest()
def main():
 base=pathlib.Path(sys.argv[1]);data=json.loads(pathlib.Path(sys.argv[2]).read_text());rows=[]
 for f in data['rows']:
    src=base/f['file'];original=src.read_bytes();assert sha(original)==f['sourceSHA'];records=[]
    with pymseed.MS3RecordReader(src,unpack_data=True) as reader:
        for i,e in enumerate(reader):
            r=f['records'][i];enc=e.encoding;n=r['samples'];body=original[r['offset']+r['dataOffset']:r['offset']+r['size']] if r['dataOffset'] else b''
            order=r['payloadOrder'];stats=None;mode=None;raw=None
            if r['encoding'] is None:
                records.append(dict(record=i,encoding=enc,samples=n,mode='external legacy encoding only',payloadSHA=r['payloadSHA']));continue
            if enc in (1,3,4,5):
                fmt={1:'i2',3:'i4',4:'f4',5:'f8'}[enc];target='<i4' if enc in (1,3) else '<'+fmt
                a=np.frombuffer(body,dtype=('>' if order==1 else '<')+fmt,count=n)
                raw=a.astype(target).tobytes();assert raw==e.np_datasamples.astype(target).tobytes(),(f['file'],i)
                mode='plain exact'
            elif enc in (10,11):
                # Byte-order 0 has chronological 8-bit subwords (and
                # chronological little-endian 16-bit subwords for Steim1).
                # Whole-word swap is a deliberately separate negative arm.
                if order==1:
                    a,stats=st.decode(body,n,enc);raw=struct.pack('<'+'i'*len(a),*a);mode='Steim exact big'
                else:
                    assert len(body)%64==0
                    normalized=b''.join(body[j:j+4][::-1] for j in range(0,len(body),4))
                    try:
                        whole,_=st.decode(normalized,n,enc)
                        wholeEqual=struct.pack('<'+'i'*len(whole),*whole)==e.np_datasamples.astype('<i4').tobytes()
                    except AssertionError:wholeEqual=False
                    norm=bytearray(normalized)
                    for off in range(0,len(body),64):
                        ctrl=struct.unpack_from('>I',normalized,off)[0]
                        for j in range(3 if off==0 else 1,16):
                            code=(ctrl>>(30-2*j))&3;at=off+4*j
                            if code==1:norm[at:at+4]=body[at:at+4]
                            elif code==2 and enc==10:norm[at:at+4]=body[at:at+2][::-1]+body[at+2:at+4][::-1]
                    a,stats=st.decode(norm,n,enc);raw=struct.pack('<'+'i'*len(a),*a);stats['wholeWordEqual']=wholeEqual
                    mode='Steim exact little chronological subwords'
                assert raw==e.np_datasamples.astype('<i4').tobytes(),(f['file'],i)
            elif enc==0:
                raw=body[:n];mode='text/header only exact physical'
            else:
                target={'i':'<i4','f':'<f4','d':'<f8'}.get(e.sampletype)
                if target:raw=e.np_datasamples.astype(target).tobytes()
                mode='external-only legacy codec'
            records.append(dict(record=i,encoding=enc,samples=n,mode=mode,payloadSHA=r['payloadSHA'],rawSHA=sha(raw) if raw is not None else None,rawBytes=len(raw) if raw is not None else None,stats=stats))
    assert len(records)==len(f['records'])
    rows.append(dict(file=f['file'],sourceSHA=f['sourceSHA'],records=records))
 print(json.dumps(dict(rows=rows,records=sum(len(f['records']) for f in rows)),separators=(',',':')))
if __name__=='__main__':main()
