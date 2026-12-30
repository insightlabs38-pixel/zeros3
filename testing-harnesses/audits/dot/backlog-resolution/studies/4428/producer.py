"""Valid alternate JPEG2000 physical framing controls, independent decoded-source check."""
import pathlib,sys,json,hashlib,struct,subprocess
root=pathlib.Path(sys.argv[1]);out=pathlib.Path(sys.argv[2]);out.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();u=lambda b:int.from_bytes(b,'big');s=pathlib.Path('studies/4427/reference.py').read_text();exec(s[s.index('def boxlist('):s.index('rows=[];held=[]')])
rows=[]
for q in json.load(open('studies/4426/out/result.json'))['rows']:
 if q['status']!='exact' or not q['file'].startswith('ffmpeg-1-'):continue
 source=root/q['file'];b=source.read_bytes();assert sha(b)==q['wireSHA'];boxes,nested,z=parse(b);fmt='gray16le'
 def decoded(p):
  r=subprocess.run(['ffmpeg','-v','error','-i',str(p),'-frames:v','1','-f','rawvideo','-pix_fmt',fmt,'pipe:1'],capture_output=True);assert r.returncode==0,r.stderr.decode();return r.stdout
 raw=decoded(source)
 controls={}
 # Last tile-part length zero is a standardized terminal representation.
 p=z['parts'][-1];a=bytearray(b);a[p['offset']+6:p['offset']+10]=bytes(4);controls['last-psot-zero']=bytes(a)
 if boxes:
  x=next(x for x in boxes if x['type']=='jp2c');off=x['offset'];n=x['length'];assert off+n==len(b) and x['header']==8
  controls['xlbox']=b[:off]+struct.pack('>I4sQ',1,b'jp2c',n+8)+b[off+8:]
  controls['to-end-box']=b[:off]+bytes(4)+b[off+4:]
 for label,v in controls.items():
  name=q['file']+'-'+label+('.jp2' if boxes else '.j2k');p=out/name;p.write_bytes(v);bx,hd,st=parse(v);x=decoded(p);assert x==raw
  rows.append(dict(file=name,source=q['file'],sourceSHA=q['wireSHA'],wireSHA=sha(v),bytes=len(v),status='external exact',control=label,rawSHA=sha(x),tileParts=len(st['parts']),boxed=bool(bx)))
print(json.dumps({'rows':rows,'bytes':sum(q['bytes'] for q in rows)},separators=(',',':')))
