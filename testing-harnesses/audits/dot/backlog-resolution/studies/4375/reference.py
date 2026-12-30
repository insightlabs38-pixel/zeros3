"""Strict length-framed GRIB 1/2 physical section directories, no magic searching."""
import pathlib,sys,json,hashlib,collections
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
def u(b):return int.from_bytes(b,'big')
def messages(b):
 pos=0;out=[];padding=[]
 while pos<len(b):
  if b[pos:pos+4]!=b'GRIB':
   assert out,('first indicator',pos)
   n=(-pos)%120;assert n>0 and n<=len(b)-pos and b[pos:pos+n]==bytes(n),('noncanonical padding',pos)
   padding.append(dict(offset=pos,length=n,sha=sha(b[pos:pos+n])));pos+=n;continue
  assert len(b)-pos>=8,('indicator',pos)
  ed=b[pos+7];assert ed in (1,2),('edition',ed)
  indicator=8 if ed==1 else 16;assert len(b)-pos>=indicator
  n=u(b[pos+4:pos+7]) if ed==1 else u(b[pos+8:pos+16])
  # Edition1 large legacy convention needs its own qualification; not guessed here.
  assert n>=indicator+4 and n<=len(b)-pos and (ed!=1 or n<1<<23),('extent',pos,n)
  end=pos+n;assert b[end-4:end]==b'7777',('terminator',pos)
  at=pos+indicator;sects=[];fields=[];last=0;grid=None;bitmap=None
  def take(num,length):
   nonlocal at
   assert length>=3+(ed==2)*2 and length<=end-4-at,('section extent',num,at,length)
   s=dict(num=num,offset=at,length=length,sha=sha(b[at:at+length]));sects.append(s);at+=length;return s
  if ed==1:
   assert at+8<=end-4;l=u(b[at:at+3]);assert l>=28;flags=b[at+7];pds=take(1,l)
   if flags&128:assert at+3<=end-4;l=u(b[at:at+3]);assert l>=6;grid=take(2,l)
   if flags&64:assert at+3<=end-4;l=u(b[at:at+3]);assert l>=6;bitmap=take(3,l)
   assert at+3<=end-4;l=u(b[at:at+3]);assert l>=11;data=take(4,l)
   fields.append(dict(product=pds['offset'],grid=grid['offset'] if grid else None,bitmap=bitmap['offset'] if bitmap else None,data=data['offset'],packing=b[data['offset']+3]>>4))
  else:
   while at<end-4:
    assert at+5<=end-4;l=u(b[at:at+4]);num=b[at+4]
    assert num in (1,2,3,4,5,6,7)
    if last==0:assert num==1 and l>=21
    elif last in (1,7):assert num in (2,3,4) and (num!=4 or grid is not None)
    elif last==2:assert num in (3,4) and (num!=4 or grid is not None)
    elif last==3:assert num==4
    else:assert num==last+1
    minima={1:21,2:5,3:14,4:9,5:11,6:6,7:5};assert l>=minima[num]
    curr=take(num,l);last=num;start=curr['offset'];z=b[start:start+l]
    if num==3:grid=curr
    elif num==4:product=curr;productTemplate=u(z[7:9])
    elif num==5:representation=curr;packing=u(z[9:11]);values=u(z[5:9])
    elif num==6:
     flag=z[5];assert flag!=254 or bitmap is not None
     if flag==0:bitmap=curr
     bitmapRef=bitmap['offset'] if flag in (0,254) and bitmap else None
     bitmapType=flag;currentBitmap=curr
    elif num==7:
     assert grid is not None
     fields.append(dict(product=product['offset'],grid=grid['offset'],representation=representation['offset'],bitmap=currentBitmap['offset'],bitmapRef=bitmapRef,bitmapType=bitmapType,data=start,packing=packing,values=values,productTemplate=productTemplate,gridTemplate=u(b[grid['offset']+12:grid['offset']+14]),points=u(b[grid['offset']+6:grid['offset']+10])))
   assert last==7
  assert at==end-4 and fields
  out.append(dict(offset=pos,length=n,edition=ed,sha=sha(b[pos:end]),indicatorSHA=sha(b[pos:pos+indicator]),endSHA=sha(b[end-4:end]),sections=sects,fields=fields))
  pos=end
 return out,padding
rows=[]
for f in json.loads(pathlib.Path('studies/4374/out/source.json').read_text())['items']:
 b=(root/f['file']).read_bytes();assert sha(b)==f['sha'];m,pad=messages(b);assert sum(x['length'] for x in m)+sum(x['length'] for x in pad)==len(b)
 # Reassemble section identity and original message exactly from directory.
 for q in m:
  start=q['offset'];ind=8 if q['edition']==1 else 16;out=b[start:start+ind]+b''.join(b[s['offset']:s['offset']+s['length']] for s in q['sections'])+b[start+q['length']-4:start+q['length']];assert sha(out)==q['sha']
 spans=sorted([(q["offset"],q["length"],q["sha"]) for q in m]+[(q["offset"],q["length"],q["sha"]) for q in pad]);pos=0;whole=bytearray()
 for off,n,digest in spans:
  assert off==pos and sha(b[off:off+n])==digest;whole.extend(b[off:off+n]);pos+=n
 assert bytes(whole)==b
 rows.append(dict(file=f['file'],sha=f['sha'],size=len(b),messages=m,padding=pad))
print(json.dumps({'rows':rows,'messages':sum(len(r['messages']) for r in rows),'editions':dict(collections.Counter(m['edition'] for r in rows for m in r['messages'])),'fields':sum(len(m['fields']) for r in rows for m in r['messages']),'paddingBytes':sum(p['length'] for r in rows for p in r['padding']),'paddingSpans':sum(len(r['padding']) for r in rows),'packing2':dict(collections.Counter(f['packing'] for r in rows for m in r['messages'] if m['edition']==2 for f in m['fields']))},separators=(',',':')))
