# extract.py W: pull classes*.dex from APKs and lib/*/*.dll from nupkgs into W/corpus; write W/data/{dev,ho}-{dex,clr}.tsv
# (key, version index, -, -, -, path) as the F34/DF109 manifest loader expects. Inert byte copies only.
import zipfile,sys,os,re,hashlib
W=sys.argv[1]; C=W+'/corpus'; os.makedirs(C,exist_ok=True); os.makedirs(W+'/data',exist_ok=True)
def vkey(v): return [int(x) if x.isdigit() else x for x in re.split(r'[.\-_]',v)]
dev_dex={'org.fdroid.fdroid','com.fsck.k9','eu.faircode.netguard'}
dev_clr={'newtonsoft.json','serilog','microsoft.extensions.primitives'}
rows={}
apks=sorted(os.listdir(W+'/dl/apk'))
for a in apks:
  if not a.endswith('.apk'): continue
  p,v=re.match(r'(.+?)-(\d.*)\.apk',a).groups()
  z=zipfile.ZipFile(W+'/dl/apk/'+a)
  for n in z.namelist():
    if re.fullmatch(r'classes\d*\.dex',n):
      out=f'{C}/{p}-{v}-{n}'; open(out,'wb').write(z.read(n))
      fam='dev-dex' if p in dev_dex else 'ho-dex'
      rows.setdefault(fam,[]).append((f'{p}/{n}',v,out))
for a in sorted(os.listdir(W+'/dl/nupkg')):
  m=re.match(r'(.+?)\.(\d+\.\d+\.\d+)\.nupkg',a); p,v=m.groups()
  z=zipfile.ZipFile(W+'/dl/nupkg/'+a)
  for n in z.namelist():
    if re.fullmatch(r'lib/[^/]+/[^/]+\.dll',n):
      tfm=n.split('/')[1]; out=f'{C}/{p}-{v}-{tfm}.dll'; open(out,'wb').write(z.read(n))
      fam='dev-clr' if p in dev_clr else 'ho-clr'
      rows.setdefault(fam,[]).append((f'{p}/{tfm}',v,out))
for fam,rs in rows.items():
  keys={}
  for k,v,o in rs: keys.setdefault(k,[]).append((vkey(v),o))
  with open(f'{W}/data/{fam}.tsv','w') as f:
    for k,vs in sorted(keys.items()):
      for i,(vk,o) in enumerate(sorted(vs)): f.write(f'{k}\t{i}\t-\t-\t-\t{o}\n')
  print(fam,len(keys),'keys',len(rs),'files',sum(os.path.getsize(o) for _,_,o in rs)//1000,'KB')
