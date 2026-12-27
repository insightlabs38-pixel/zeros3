import pathlib,json,subprocess,hashlib,zipfile,re,sys
d=pathlib.Path(__file__).parent;data=pathlib.Path(sys.argv[1]);data.mkdir(exist_ok=True,parents=True);r=json.loads((d/'releases.json').read_text());out=[]
for v in ['v2.3.0','v2.3.1','v2.3.2']:
 x=next(z for z in r if z['tag_name']==v);a=next(a for a in x['assets']if a['name'].endswith('-release.apk'));assert a['digest'].startswith('sha256:');p=data/a['name']
 subprocess.run(['curl','--max-time','45','--retry','1','-sSfL',a['browser_download_url'],'-o',str(p)],check=True)
 b=p.read_bytes();h=hashlib.sha256(b).hexdigest();assert len(b)==a['size'] and h==a['digest'][7:]
 with zipfile.ZipFile(p)as z:
  for member in sorted(n for n in z.namelist()if re.fullmatch(r'classes[0-9]*\.dex',n)):
   raw=z.read(member);q=data/(v+'-'+member);q.write_bytes(raw);out.append(dict(version=v,apk=a['name'],url=a['browser_download_url'],apk_sha256=h,asset_bytes=len(b),member=member,file=str(q),bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest()));print(v,member,len(raw),out[-1]['sha256'],flush=True)
(d/'manifest.json').write_text(json.dumps(out,indent=2)+'\n')
