"""Independent strict JPEG2000 codestream/tile-part and JP2 physical directory."""
import pathlib,sys,json,hashlib,struct,math,collections
roots=[pathlib.Path(x) for x in sys.argv[1:4]];sha=lambda b:hashlib.sha256(b).hexdigest();u=lambda b:int.from_bytes(b,'big')
def boxlist(b,start,end):
 pos=start;out=[]
 while pos<end:
  assert end-pos>=8
  length=u(b[pos:pos+4]);kind=b[pos+4:pos+8];header=8
  if length==1:assert end-pos>=16;length=u(b[pos+8:pos+16]);header=16
  elif length==0:length=end-pos
  assert length>=header and length<=end-pos
  out.append(dict(type=kind.decode('latin1'),offset=pos,header=header,length=length,sha=sha(b[pos:pos+length]),bodySHA=sha(b[pos+header:pos+length])));pos+=length
 assert pos==end;return out
def codestream(b,start,end):
 assert b[start:start+2]==b'\xff\x4f' and b[end-2:end]==b'\xff\xd9';at=start+2;main=[];parts=[];size=None;coding=None;seen={};totals={}
 def marker(pos,limit):
  assert pos+2<=limit and b[pos]==255 and b[pos+1] not in (0,255)
  code=b[pos+1];assert code not in (0x4f,0x90,0x93,0xd9) and not 0x30<=code<=0x3f
  assert pos+4<=limit;n=u(b[pos+2:pos+4]);assert n>=2 and n+2<=limit-pos
  return dict(marker=code,offset=pos,length=n+2,sha=sha(b[pos:pos+n+2])),b[pos+4:pos+n+2]
 while at<end-2 and b[at:at+2]!=b'\xff\x90':
  m,z=marker(at,end-2)
  if not main:assert m['marker']==0x51
  if m['marker']==0x51:
   assert size is None and len(z)>=36
   rs=u(z[:2]);xs,ys,xo,yo,xt,yt,xto,yto=struct.unpack('>8I',z[2:34]);nc=u(z[34:36]);assert nc>0 and len(z)==36+3*nc and xs>xo and ys>yo and xt>0 and yt>0 and xto<=xo<xto+xt and yto<=yo<yto+yt
   gx=(xs-xto+xt-1)//xt;gy=(ys-yto+yt-1)//yt;assert gx*gy<=65535
   cs=[]
   for i in range(nc):
    ss,xr,yr=z[36+3*i:39+3*i];assert xr>0 and yr>0;cs.append(dict(precision=(ss&127)+1,signed=bool(ss&128),xSub=xr,ySub=yr))
   size=dict(rsiz=rs,width=xs-xo,height=ys-yo,xSize=xs,ySize=ys,xOrigin=xo,yOrigin=yo,tileWidth=xt,tileHeight=yt,tileXOrigin=xto,tileYOrigin=yto,grid=[gx,gy],components=cs)
  if m['marker']==0x52:
   assert coding is None and len(z)>=10
   coding=dict(style=z[0],progression=z[1],layers=u(z[2:4]),mct=z[4],decomposition=z[5],codeblockWidth=(1<<(z[6]+2)),codeblockHeight=(1<<(z[7]+2)),codeblockStyle=z[8],transform=z[9])
  main.append(m);at+=m['length']
 assert size is not None and coding is not None and main
 while at<end-2:
  pos=at;assert b[at:at+2]==b'\xff\x90' and at+12<=end-2 and u(b[at+2:at+4])==10
  tile=u(b[at+4:at+6]);psot=u(b[at+6:at+10]);part=b[at+10];total=b[at+11];assert tile<size['grid'][0]*size['grid'][1] and part==seen.get(tile,0)
  seen[tile]=part+1
  if total:assert part<total and (tile not in totals or totals[tile]==total);totals[tile]=total
  stop=at+psot if psot else end-2;assert stop>=at+14 and stop<=end-2
  at+=12;head=[]
  while at<stop and b[at:at+2]!=b'\xff\x93':
   m,z=marker(at,stop);head.append(m);at+=m['length']
  assert at+2<=stop and b[at:at+2]==b'\xff\x93';body=at+2
  if psot==0:assert stop==end-2 and (not total or part+1==total)
  parts.append(dict(tile=tile,part=part,total=total,offset=pos,length=stop-pos,headerBytes=body-pos,bodyOffset=body,bodyBytes=stop-body,psot=psot,sha=sha(b[pos:stop]),headerSHA=sha(b[pos:body]),bodySHA=sha(b[body:stop]),markers=head));at=stop
 assert at==end-2 and len(seen)==size['grid'][0]*size['grid'][1] and all(seen[t]==n for t,n in totals.items())
 return dict(offset=start,length=end-start,sha=sha(b[start:end]),mainSHA=sha(b[start:parts[0]['offset']]),size=size,coding=coding,main=main,parts=parts)
def parse(b):
 if b[:2]==b'\xff\x4f':return [],[],codestream(b,0,len(b))
 boxes=boxlist(b,0,len(b));assert boxes[0]['type']=='jP  ' and b[8:12]==b'\r\n\x87\n'
 jp=[x for x in boxes if x['type']=='jp2c'];headers=[x for x in boxes if x['type']=='jp2h'];assert len(jp)==len(headers)==1
 x=jp[0];h=headers[0];nested=boxlist(b,h['offset']+h['header'],h['offset']+h['length']);assert nested[0]['type']=='ihdr'
 z=codestream(b,x['offset']+x['header'],x['offset']+x['length']);i=nested[0];a=b[i['offset']+i['header']:i['offset']+i['length']];assert len(a)==14 and u(a[:4])==z['size']['height'] and u(a[4:8])==z['size']['width'] and u(a[8:10])==len(z['size']['components'])
 return boxes,nested,z
rows=[];held=[]
for i,root in enumerate(roots):
 manifest=json.load(open(f'studies/{4424+i}/out/result.json'));entries=manifest if isinstance(manifest,list) else manifest['rows']
 for q in entries:
  if 'file' not in q or q.get('status')=='producer refused':continue
  b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA']
  try:boxes,nested,stream=parse(b)
  except AssertionError:
   assert q['file']=='JPEG2000-embedded-sequence-delimiter.dcm-0.j2k';held.append(dict(file=q['file'],study=4424+i,sourceSHA=sha(b),bytes=len(b),reason='invalid declared tile geometry'));continue
  # Physical complete reconstruction from independently located original spans.
  z=stream;start=z['offset'];end=start+z['length'];replay=b[:start]+b[start:z['parts'][0]['offset']]+b''.join(b[t['offset']:t['offset']+t['length']] for t in z['parts'])+b[end-2:];assert replay==b
  rows.append(dict(file=q['file'],study=4424+i,sourceSHA=sha(b),bytes=len(b),producerStatus=q.get('status','original exact wire'),boxes=boxes,headerBoxes=nested,stream=stream));print(q['file'],len(stream['parts']),file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'files':len(rows),'tileParts':sum(len(r['stream']['parts']) for r in rows),'wireBytes':sum(r['bytes'] for r in rows),'boxed':sum(bool(r['boxes']) for r in rows),'held':held},separators=(',',':')))
