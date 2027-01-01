from pathlib import Path
import sys,json
import tensorstore as ts
def file(loc):
 t,rest=loc.split('::',1);p,o,n=rest.rsplit(':',2);assert t in ('btreenode','versionnode','value');return p
def main():
 for label,root in [('uncompressed',Path(sys.argv[1])),('compressed',Path(sys.argv[2]))]:
  for mode in ('single','numbered'):
   p=root/mode;openbase={'driver':'file','path':str(p)+'/'}
   base=ts.KvStore.open(openbase).result();dump=ts.ocdbt.dump(base).result();versions={v['generation_number']:(v,set())for v in dump['versions']}
   def walkver(loc,anc):
    paths=anc|{file(loc)};d=ts.ocdbt.dump(base,loc).result()
    for v in d['entries']:
     if d['height']==0:versions[v['generation_number']]=(v,paths)
     else:walkver(v['location'],paths)
   for v in dump['version_tree_nodes']:walkver(v['location'],set())
   def walkbt(loc,paths):
    paths.add(file(loc));d=ts.ocdbt.dump(base,loc).result()
    for x in d['entries']:
     if d['height']>0:walkbt(x['location'],paths)
     elif 'indirect_value'in x:paths.add(file(x['indirect_value']))
   info=[dict(generation=g,keys=v['root']['statistics']['num_keys'],treebytes=v['root']['statistics']['num_tree_bytes'],indirectbytes=v['root']['statistics']['num_indirect_value_bytes'],commit_time_ns=v['commit_time'])for g,(v,_) in sorted(versions.items())]
   for g,(v,anc) in sorted(versions.items()):
    paths=set(anc);paths.add('manifest.ocdbt')
    if mode=='numbered':paths.add(max(x.name for x in p.glob('manifest.*') if x.name!='manifest.ocdbt'))
    if 'location'in v['root']:walkbt(v['root']['location'],paths)
    assert all((p/x).is_file() for x in paths)
    print(json.dumps(dict(label=label,mode=mode,generation=g,files=sorted(paths),versions=info),sort_keys=True,separators=(',',':')))
if __name__=='__main__':main()
