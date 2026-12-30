"""Exact reduced-resolution whole JPEG2000 image using only low-resolution packets."""
import pathlib,sys,json,hashlib,struct,subprocess,collections
roots={4426:pathlib.Path(sys.argv[1]),4428:pathlib.Path(sys.argv[2])};sha=lambda b:hashlib.sha256(b).hexdigest()
docs={q['file']:q for q in json.load(open('studies/4427/out/result.json'))['rows']+json.load(open('studies/4430/out/result.json'))['rows']}
rows=[]
for r in json.load(open('studies/4435/out/result.json'))['rows']:
 b=(roots[r['study']]/r['file']).read_bytes();assert sha(b)==r['sourceSHA'];s=docs[r['file']]['stream'];g=s['size'];cod=s['coding']; assert g['xOrigin']==g['yOrigin']==0 and len(g['components'])==1 and g['components'][0]['xSub']==g['components'][0]['ySub']==1 and cod['layers']==1 and cod['style']&1==0 and cod['progression'] in (0,2)
 D=cod['decomposition'];main=b[s['offset']:s['parts'][0]['offset']];raw=b[s['offset']:s['offset']+s['length']];fmt='gray' if g['components'][0]['precision']<=8 else 'gray16le'
 def lowres(data,reduce):
  proc=subprocess.run(['ffmpeg','-v','error','-lowres',str(reduce),'-f','j2k_pipe','-i','pipe:0','-frames:v','1','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],input=data,capture_output=True);assert proc.returncode==0,proc.stderr[:200];return proc.stdout
 maps=[]
 for t,p in zip(r['tiles'],s['parts']):
  assert t['tile']==p['tile'] and t['part']==p['part']==0;tile=p['tile'];gx,gy=g['grid'];tx,ty=tile%gx,tile//gx;cx=g['tileXOrigin']+tx*g['tileWidth'];cy=g['tileYOrigin']+ty*g['tileHeight'];x,y=max(cx,g['xOrigin']),max(cy,g['yOrigin']);X,Y=min(cx+g['tileWidth'],g['xSize']),min(cy+g['tileHeight'],g['ySize'])
  ceil=lambda x,k:(x+k-1)//k
  levels=[]
  for level in range(D+1):
   d=1<<(D-level);x0,x1=ceil(x,d),ceil(X,d);y0,y1=ceil(y,d),ceil(Y,d)
   if x1>x0 and y1>y0:assert (x1-1)//32768==x0//32768 and (y1-1)//32768==y0//32768;levels.append(level)
  assert len(levels)==len(t['packets']);maps.append((p,t['packets'],levels))
 views=[]
 for reduce in (1,2,3):
  out=bytearray(main);keep=0;data=0;headers=len(main);omitted=0
  for p,packets,levels in maps:
   body=bytearray()
   for k,j in zip(levels,packets):
    if k<=D-reduce:body.extend(b[j['offset']:j['offset']+j['length']]);keep+=1;data+=j['length']
    else:body.extend(b[j['offset']:j['offset']+6]);body.extend(b'\0\xff\x92');omitted+=1
   h=bytearray(b[p['offset']:p['bodyOffset']]);struct.pack_into('>I',h,6,len(h)+len(body));headers+=len(h);out.extend(h);out.extend(body)
  out.extend(b'\xff\xd9');a=lowres(raw,reduce);z=lowres(out,reduce);assert a==z,(r['file'],reduce)
  views.append(dict(reduce=reduce,wireBytes=len(out),wireSHA=sha(out),retained=keep,omitted=omitted,sourceRead=headers+data,outputBytes=len(z),outputSHA=sha(z)))
 rows.append(dict(file=r['file'],study=r['study'],sourceSHA=r['sourceSHA'],originalCodestreamBytes=len(raw),views=views));print(r['file'],[v['wireBytes'] for v in views],file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'views':sum(len(r['views']) for r in rows),'originalBytes':sum(r['originalCodestreamBytes']*len(r['views']) for r in rows),'previewBytes':sum(v['wireBytes'] for r in rows for v in r['views']),'sourceRead':sum(v['sourceRead'] for r in rows for v in r['views'])},separators=(',',':')))
