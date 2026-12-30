import sys,pathlib,struct,json,hashlib,zlib
import pydicom,numpy as np
sha=lambda b:hashlib.sha256(b).hexdigest()
def recipe(wire,raw,rows,cols,samples,width):
    pixels=rows*cols;stride=samples*width;h=struct.unpack_from('<16I',wire);assert h[0]==stride
    cuts=list(h[1:stride+1])+[len(wire)]
    result=bytearray(wire[:64]);count=0
    for i,(start,end) in enumerate(zip(cuts,cuts[1:])):
        segment=wire[start:end];at=pos=0;controls=bytearray();lane=(i//width)*width+width-1-i%width;sample=raw[lane::stride]
        while pos<pixels:
            ctrl=segment[at];at+=1;controls.append(ctrl)
            if ctrl==128:continue
            if ctrl<128:
                n=ctrl+1;assert sample[pos:pos+n]==segment[at:at+n];at+=n
            else:
                n=257-ctrl;assert sample[pos:pos+n]==bytes([segment[at]])*n;at+=1
            pos+=n;assert pos<=pixels
        tail=segment[at:];assert tail in (b'',b'\0')
        result+=struct.pack('<IB',len(controls),len(tail))+controls;count+=len(controls)
    return bytes(result),count
def replay(plan,raw,rows,cols,samples,width):
    pixels=rows*cols;stride=samples*width;out=bytearray(plan[:64]);p=64
    h=struct.unpack_from('<16I',out);assert h[0]==stride
    for i in range(stride):
        assert len(out)==h[i+1]
        count,pad=struct.unpack_from('<IB',plan,p);p+=5;controls=plan[p:p+count];p+=count
        assert len(controls)==count and pad in (0,1)
        lane=(i//width)*width+width-1-i%width;sample=raw[lane::stride];pos=0
        for ctrl in controls:
            out.append(ctrl)
            if ctrl==128:continue
            if ctrl<128:
                n=ctrl+1;out+=sample[pos:pos+n]
            else:
                n=257-ctrl;v=sample[pos];assert sample[pos:pos+n]==bytes([v])*n;out.append(v)
            pos+=n;assert pos<=pixels
        assert pos==pixels;out+=b'\0'*pad
    assert p==len(plan);return bytes(out)
def main():
    folder=pathlib.Path(sys.argv[1])/'vendor/pydicom/data/test_files';der=pathlib.Path(sys.argv[2])
    rows=[]
    for receipt,directory in [(sys.argv[3],folder),(sys.argv[4],der)]:
        for r in json.loads(pathlib.Path(receipt).read_text()):
            source=directory/r['file'];data=source.read_bytes();assert sha(data)==r['sourceSHA']
            d=pydicom.dcmread(source);word=r['width'];shape=(len(r['frames']),r['rows'],r['cols'],r['samples'])
            a=pydicom.pixels.pixel_array(source,raw=True).astype(('<i' if d.PixelRepresentation else '<u')+str(word)).reshape(shape)
            for f in r['frames']:
                wire=data[f['wireOffset']:f['wireOffset']+f['wireBytes']];raw=a[f['frame']].tobytes()
                assert sha(raw)==f['rawSHA'] and sha(wire)==f['wireSHA']
                plan,count=recipe(wire,raw,r['rows'],r['cols'],r['samples'],word)
                assert replay(plan,raw,r['rows'],r['cols'],r['samples'],word)==wire
                rows.append(dict(file=r['file'],frame=f['frame'],rawSHA=sha(raw),wireSHA=sha(wire),recipeSHA=sha(plan),rawBytes=len(raw),wireBytes=len(wire),recipeBytes=len(plan),controlCount=count,compressedWire=len(zlib.compress(wire,3)),compressedRecipe=len(zlib.compress(plan,3))))
    print(json.dumps(dict(rows=rows,wireBytes=sum(r['wireBytes'] for r in rows),rawBytes=sum(r['rawBytes'] for r in rows),recipeBytes=sum(r['recipeBytes'] for r in rows),compressedWire=sum(r['compressedWire'] for r in rows),compressedRecipe=sum(r['compressedRecipe'] for r in rows),controls=sum(r['controlCount'] for r in rows)),separators=(',',':')))
if __name__=='__main__':main()
