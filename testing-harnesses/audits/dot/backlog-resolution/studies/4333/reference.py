import pathlib,sys,json,struct,hashlib,zlib,importlib.util
root=pathlib.Path(__file__).parents[1]
def mod(name,path):
    s=importlib.util.spec_from_file_location(name,path);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
phys=mod('physical',root/'4326/reference.py');steim=mod('steim',root/'4328/steim_reference.py')
sha=lambda b:hashlib.sha256(b).hexdigest()
def form(code,v,enc):
    if code==1:return 4,8,0
    if enc==10:return (2,16,0) if code==2 else (1,32,0)
    k=v>>30
    if code==2:return {1:(1,30,2),2:(2,15,2),3:(3,10,2)}[k]
    return {0:(5,6,2),1:(6,5,2),2:(7,4,4)}[k]
def make_recipe(wire,raw,enc):
    a,_=steim.decode(wire,len(raw),enc);assert a==raw
    n=len(raw);frames=len(wire)//64;out=bytearray(struct.pack('<4sBII',b'STR1',enc,n,frames));seen=0;trailing=0;opaque=0
    for fi in range(frames):
        w=struct.unpack_from('>16I',wire,fi*64);start=3 if fi==0 else 1
        mask=sum(1<<i for i in range(start,16) if not ((w[0]>>(30-2*i))&3) and w[i]!=0)
        out+=struct.pack('>IH',w[0],mask)
        for i in range(start,16):
            code=(w[0]>>(30-2*i))&3;v=w[i]
            if code==0:
                if mask>>i&1:out+=struct.pack('>I',v);opaque+=1
                continue
            count,bits,high=form(code,v,enc)
            if high:out.append(v>>(32-high))
            for j in range(count-1,-1,-1):
                d=(v>>(j*bits))&((1<<bits)-1)
                if seen==0 or seen>=n:
                    out+=d.to_bytes((bits+7)//8,'big');trailing+=seen>=n
                else:
                    delta=steim.signed((raw[seen]-raw[seen-1])&0xffffffff,32)
                    assert -(1<<(bits-1))<=delta<(1<<(bits-1)) and d==delta&((1<<bits)-1)
                seen+=1
    return bytes(out),trailing,opaque
def rebuild(plan,raw):
    at=0
    def take(n):
        nonlocal at
        assert at+n<=len(plan);r=plan[at:at+n];at+=n;return r
    signature,enc,n,frames=struct.unpack('<4sBII',take(13));assert signature==b'STR1' and n==len(raw) and n>0
    out=bytearray();seen=0
    for fi in range(frames):
        ctrl,mask=struct.unpack('>IH',take(6));w=[ctrl]+[0]*15;start=3 if fi==0 else 1
        if fi==0:w[1]=raw[0]&0xffffffff;w[2]=raw[-1]&0xffffffff
        assert not mask&((1<<start)-1)
        for i in range(start,16):
            code=(ctrl>>(30-2*i))&3
            if code==0:
                if mask>>i&1:w[i]=struct.unpack('>I',take(4))[0]
                continue
            assert not (mask>>i&1)
            high=0;v=0
            if enc==11 and code in (2,3):
                high=take(1)[0]
                # For code3/7x4 the recipe stores four high bits; distinguish
                # from two-bit dnib by prefix values 8..11.
                if code==3 and high>=8:v=high<<28
                else:v=high<<30
            count,bits,top=form(code,v,enc)
            if top==4:assert high in range(8,12)
            for j in range(count-1,-1,-1):
                if seen==0 or seen>=n:d=int.from_bytes(take((bits+7)//8),'big');assert d<1<<bits
                else:d=(raw[seen]-raw[seen-1])&((1<<bits)-1)
                v|=d<<(j*bits);seen+=1
            w[i]=v
        out+=struct.pack('>16I',*w)
    assert at==len(plan) and seen>=n
    return bytes(out)
def main():
    base=pathlib.Path(sys.argv[1]);physical=json.loads(pathlib.Path(sys.argv[2]).read_text());sample=json.loads(pathlib.Path(sys.argv[3]).read_text());rows=[]
    for f,g in zip(physical['rows'],sample['rows']):
        assert f['file']==g['file'];data=(base/f['file']).read_bytes();assert sha(data)==f['sourceSHA']
        for r,q in zip(f['records'],g['records']):
            if r['encoding'] not in (10,11):continue
            wire=data[r['payloadOffset']:r['payloadOffset']+r['payloadBytes']];raw,stats=steim.decode(wire,r['samples'],r['encoding'])
            rawBytes=struct.pack('<'+'i'*len(raw),*raw);assert sha(rawBytes)==q['storedWordSHA'] and sha(wire)==q['payloadSHA']
            plan,tail,opaque=make_recipe(wire,raw,r['encoding'])
            assert rebuild(plan,raw)==wire,(f['file'],r['offset'])
            rows.append(dict(file=f['file'],record=q['record'],encoding=r['encoding'],rawSHA=sha(rawBytes),wireSHA=sha(wire),recipeSHA=sha(plan),samples=len(raw),wireBytes=len(wire),recipeBytes=len(plan),compressedWire=len(zlib.compress(wire,3)),compressedRecipe=len(zlib.compress(plan,3)),tailDiffs=tail,nonzeroOpaqueWords=opaque))
    print(json.dumps(dict(rows=rows,records=len(rows),wireBytes=sum(r['wireBytes'] for r in rows),recipeBytes=sum(r['recipeBytes'] for r in rows),compressedWire=sum(r['compressedWire'] for r in rows),compressedRecipe=sum(r['compressedRecipe'] for r in rows),tailDiffs=sum(r['tailDiffs'] for r in rows),opaqueWords=sum(r['nonzeroOpaqueWords'] for r in rows)),separators=(',',':')))
if __name__=='__main__':main()
