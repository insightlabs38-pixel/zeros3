import pathlib,sys,json,importlib.util,contextlib,io,collections
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('sources4051',base/'4051/witness.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);cpp=x.cpp;j=cpp.j

def main(root,jar):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.main(root,pathlib.Path(jar))
 assert json.loads(buf.getvalue())==json.load(open(base/'4051/out/witness.json'));out=[]
 for p in sorted(root.glob('*.orc')):
  raw=p.read_bytes();r=j.inspect(p);assert r['compression']==4;totals=collections.defaultdict(lambda:[0,0,0,0]);stripes=[]
  for stripe in r['stripes']:
   stripes.append((stripe['rows'],stripe['index'],stripe['data'],stripe['footer']))
   for k,c,off,n,chunks,orig,sha in stripe['streams']:
    plain,nc,no=cpp.decode(raw[off:off+n],4,r['compressionBlock']);assert nc==chunks and no==orig and j.m.sha(plain)==sha
    a=totals[k];a[0]+=n;a[1]+=len(plain);a[2]+=chunks;a[3]+=orig
  out.append({'file':p.name,'sourceSHA':r['sha'],'bytes':r['bytes'],'rows':r['rows'],'writer':r['writer'],'block':r['compressionBlock'],'stripes':len(stripes),'stripeRows':sum(s[0]for s in stripes),'indexBytes':sum(s[1]for s in stripes),'dataBytes':sum(s[2]for s in stripes),'stripeFooterBytes':sum(s[3]for s in stripes),'streamTotals':{str(k):dict(zip(('physical','decoded','chunks','original'),v))for k,v in sorted(totals.items())}})
 print(json.dumps({'files':out},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
