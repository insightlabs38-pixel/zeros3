import sys,pathlib,importlib.util,json,gzip,hashlib
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('exacttar4124',base/'4124/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x)
def sha(b):return hashlib.sha256(b).hexdigest()
def main(root,source):
 root=pathlib.Path(root);source=pathlib.Path(source);root.mkdir(exist_ok=True)
 records=json.loads((base/'4088/out/result.json').read_text());known={q['sha']for q in records['rawFiles']}
 actual=json.loads((base/'4124/out/result.json').read_text())['results'];by={q['name']:q for q in actual}
 out={'members':{},'archives':[]}
 for n in ('chromFa.tar.gz','chromFaMasked.tar.gz'):
  raw=gzip.decompress((source/n).read_bytes());assert sha(raw)==by[n]['rawSHA']
  v=x.ExactTar(raw,known);assert v.known==by[n]['alreadyKnownMemberBytes'] and len(v.literal)==by[n]['literalBytes']
  b=bytes(v.literal);(root/(n+'.raw')).write_bytes(raw);(root/(n+'.literal')).write_bytes(b)
  for h,data in v.members.items():
   assert h in known
   if h not in out['members']:(root/(h+'.fa')).write_bytes(data);out['members'][h]={'path':h+'.fa','bytes':len(data),'sha':h}
  spans=[]
  for a,z,k,p in v.spans:spans.append({'kind':k,'offset':p if k=='literal' else 0,'length':z-a,'member':p if k=='member' else ''})
  out['archives'].append({'name':n,'rawPath':n+'.raw','rawSHA':sha(raw),'rawBytes':len(raw),'literalPath':n+'.literal','literalSHA':sha(b),'literalBytes':len(b),'spans':spans})
 return out
if __name__=='__main__':print(json.dumps(main(sys.argv[1],sys.argv[2]),sort_keys=True,separators=(',',':')))
