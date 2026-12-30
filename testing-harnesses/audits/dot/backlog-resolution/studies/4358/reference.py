"""Hybrid same-position exact frame reuse and Steim control recipe."""
import pathlib,sys,json,struct,hashlib,zlib,importlib.util
root=pathlib.Path(__file__).parents[1];spec=importlib.util.spec_from_file_location('rec',root/'4333/reference.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
sha=lambda b:hashlib.sha256(b).hexdigest()
def groups(words,fi,enc):
 start=3 if fi==0 else 1
 for i in range(start,16):
    code=(words[0]>>(30-2*i))&3
    if code:yield i,*m.form(code,words[i],enc)
def make(source,target,raw,enc):
 n=len(raw);frames=len(target)//64;plan=bytearray(struct.pack('<4sBII',b'HST1',enc,n,frames));mask=bytearray((frames+7)//8);seen=0;retained=bytearray();reused=0
 for fi in range(frames):
    fr=target[fi*64:(fi+1)*64];w=struct.unpack('>16I',fr);start=3 if fi==0 else 1
    if fr==source[fi*64:(fi+1)*64]:
        mask[fi//8]|=1<<(fi%8);reused+=64;seen+=sum(g[1] for g in groups(w,fi,enc));continue
    filler=sum(1<<i for i in range(start,16) if ((w[0]>>(30-2*i))&3)==0 and w[i]!=0)
    retained+=struct.pack('>IH',w[0],filler)
    for i in range(start,16):
        code=(w[0]>>(30-2*i))&3;v=w[i]
        if not code:
            if filler>>i&1:retained+=struct.pack('>I',v)
            continue
        count,bits,high=m.form(code,v,enc)
        if high:retained.append(v>>(32-high))
        for j in range(count-1,-1,-1):
            d=(v>>(j*bits))&((1<<bits)-1)
            if seen==0 or seen>=n:retained+=d.to_bytes((bits+7)//8,'big')
            else:assert d==(raw[seen]-raw[seen-1])&((1<<bits)-1)
            seen+=1
 assert seen>=n
 return bytes(plan+mask+retained),reused
def rebuild(source,plan,raw):
 at=0;seen=0;out=bytearray()
 def take(n):
    nonlocal at
    assert at+n<=len(plan);p=plan[at:at+n];at+=n;return p
 signature,enc,n,frames=struct.unpack('<4sBII',take(13));assert signature==b'HST1' and len(raw)==n;mask=take((frames+7)//8)
 for fi in range(frames):
    if mask[fi//8]>>(fi%8)&1:
        frame=source[fi*64:(fi+1)*64];assert len(frame)==64
        w=struct.unpack('>16I',frame);seen+=sum(g[1] for g in groups(w,fi,enc));out+=frame;continue
    ctrl,filler=struct.unpack('>IH',take(6));w=[ctrl]+[0]*15;start=3 if fi==0 else 1
    if fi==0:w[1]=raw[0]&0xffffffff;w[2]=raw[-1]&0xffffffff
    for i in range(start,16):
        code=(ctrl>>(30-2*i))&3
        if not code:
            if filler>>i&1:w[i]=struct.unpack('>I',take(4))[0]
            continue
        v=0
        if enc==11 and code!=1:
            high=take(1)[0];v=high<<28 if code==3 and high>=8 else high<<30
        count,bits,top=m.form(code,v,enc)
        for j in range(count-1,-1,-1):
            d=int.from_bytes(take((bits+7)//8),'big') if seen==0 or seen>=n else (raw[seen]-raw[seen-1])&((1<<bits)-1)
            assert d<1<<bits;v|=d<<(j*bits);seen+=1
        w[i]=v
    out+=struct.pack('>16I',*w)
 assert at==len(plan) and seen>=n
 return bytes(out)
def main():
 v2=pathlib.Path(sys.argv[1]);v3=pathlib.Path(sys.argv[2]);p=json.loads(pathlib.Path(sys.argv[3]).read_text())['rows'][0];q=next(f for f in json.loads(pathlib.Path(sys.argv[4]).read_text())['rows'] if 'encoding11' in f['file'])
 a=(v2/p['file']).read_bytes();b=(v3/q['file']).read_bytes();assert sha(a)==p['sourceSHA'] and sha(b)==q['sourceSHA'];rows=[]
 for i,(r,s) in enumerate(zip(p['records'],q['records'])):
    old=a[r['offset']+r['dataOffset']:r['offset']+r['size']];new=b[s['payloadOffset']:s['payloadOffset']+s['payloadBytes']]
    raw,_=m.steim.decode(old,r['samples'],11);target_raw,_=m.steim.decode(new,s['samples'],11);assert raw==target_raw
    plan,n=make(old,new,raw,11);baseline,_,_=m.make_recipe(new,raw,11);assert rebuild(old,plan,raw)==new
    rows.append(dict(record=i,sourceSHA=sha(old),targetSHA=sha(new),rawSHA=sha(struct.pack('<'+'i'*len(raw),*raw)),hybridSHA=sha(plan),fullRecipe=len(baseline),hybridRecipe=len(plan),fullZlib=len(zlib.compress(baseline,3)),hybridZlib=len(zlib.compress(plan,3)),reused=n))
 print(json.dumps(dict(rows=rows,**{k:sum(r[k] for r in rows) for k in ('fullRecipe','hybridRecipe','fullZlib','hybridZlib','reused')}),separators=(',',':')))
if __name__=='__main__':main()
