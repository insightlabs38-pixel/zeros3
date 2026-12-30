import pathlib,sys,json,contextlib,io,importlib.util
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('wide4108',base/'4108/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def main(root,src):
 root=pathlib.Path(root);buf=io.StringIO()
 with contextlib.redirect_stdout(buf):x.x.main(root,pathlib.Path(src))
 assert json.loads(buf.getvalue())==json.load(open(base/'4106/out/result.json'))
 b,_=x.x.bgzf((root/'intervals.bed.gz.csi').read_bytes());index,shift,depth=x.x.csi(b);q=json.load(open(base/'4108/out/result.json'));assert q['minShift']==shift and q['depth']==depth
 cases=[]
 for r in q['cases']:
  name=r['reference'];bins=sorted(index[name.encode()][0]);a,z=r['start'],r['end'];expected=[k for k in bins if (p:=x.geom(k,shift,depth))[0]<z and p[1]>a]
  assert len(expected)==r['overlappingExistingBins'];cases.append({'reference':name,'start':a,'end':z,'want':expected})
 print(json.dumps({'shift':shift,'depth':depth,'refs':{k.decode():sorted(v[0])for k,v in index.items()},'cases':cases},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1],sys.argv[2])
