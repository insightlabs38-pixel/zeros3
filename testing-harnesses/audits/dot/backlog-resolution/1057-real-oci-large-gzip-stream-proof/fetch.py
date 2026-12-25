import hashlib,json,pathlib,urllib.request,urllib.parse,urllib.error,sys
p=pathlib.Path(__file__).parent;dest=pathlib.Path('/tmp/zs-oci1057-corpus');m=pathlib.Path(sys.argv[1]);a=json.load(open(m/'results.json'));r=next(x for x in a if x['family']=='golang:latest' and x['epoch']==3);mf=json.load(open(m/(r['manifest'][7:]+'.json')));l=mf['layers'][3];d=r['diff_ids'][3];assert l['size']<=110<<20 and l['mediaType']=='application/vnd.oci.image.layer.v1.tar+gzip'
class Strip(urllib.request.HTTPRedirectHandler):
 def redirect_request(self,req,fp,code,msg,headers,newurl):
  new=super().redirect_request(req,fp,code,msg,headers,newurl)
  if new and urllib.parse.urlsplit(req.full_url).netloc!=urllib.parse.urlsplit(newurl).netloc:new.remove_header('Authorization')
  return new
op=urllib.request.build_opener(Strip())
record={'family':r['family'],'manifest':r['manifest'],'config':r['config'],'descriptor':l,'diffid':d}
try:
 q=urllib.parse.urlencode({'service':'registry.docker.io','scope':'repository:library/golang:pull'})
 with op.open('https://auth.docker.io/token?'+q,timeout=20) as f:token=json.loads(f.read(65536))['token']
 req=urllib.request.Request('https://registry-1.docker.io/v2/library/golang/blobs/'+l['digest'],headers={'Authorization':'Bearer '+token})
 path=dest/(l['digest'][7:]+'.gz');h=hashlib.sha256();n=0
 with op.open(req,timeout=30) as f,open(path.with_suffix('.part'),'wb') as out:
  while (b:=f.read(1<<20)):
   n+=len(b)
   if n>l['size']:raise ValueError('descriptor byte bound')
   h.update(b);out.write(b)
 assert n==l['size'] and 'sha256:'+h.hexdigest()==l['digest']
 path.with_suffix('.part').rename(path)
 with open(path,'rb') as f:f.seek(-4,2);isize=int.from_bytes(f.read(4),'little')
 record.update(status='verified',bytes=n,trailer_isize=isize)
except urllib.error.HTTPError as e:record.update(status='http_unavailable',code=e.code)
except (TimeoutError,urllib.error.URLError) as e:record.update(status='network_unavailable',error_type=type(e).__name__)
print(json.dumps(record,indent=2))
