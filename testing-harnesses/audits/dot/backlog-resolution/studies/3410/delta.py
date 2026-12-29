import pathlib,sys,json,hashlib,os
root=pathlib.Path(__file__).resolve().parent.parent
exec(compile((root/'3404/reference.py').read_text().split('results=[]')[0],'extfs_xattr_reference','exec'))
base=pathlib.Path(sys.argv[1]);a=base/'zs-ext-xattr3403/xattrs.img';b=base/'zs-ext-update3408/updated.img'
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
m=json.load(open(root/'3408/out/result.json'));assert digest(a)==m['source_sha'] and digest(b)==m['wire_sha']
x,y=Image(a),Image(b);rx,ry=x.report(),y.report();assert x.bs==y.bs==4096
changed=set()
with a.open('rb')as f,b.open('rb')as g:
 for k in range(x.blocks):
  u=f.read(x.bs);v=g.read(x.bs);assert len(u)==len(v)==x.bs
  if u!=v:changed.add(k)
def collect(fs,report):
 result={}
 for row in report['records']:
  r=fs.inode(row['inode']);xa,_=attributes(fs,r)
  result[row['path']]=dict(row=row,attr={k:hashlib.sha256(v).hexdigest() for k,v in xa.items()},mapping=fs.mappings(r) if r['kind']==0x8000 else [])
 return result
old,new=collect(x,rx),collect(y,ry)
old_inode={};new_inode={}
for p,z in old.items():old_inode.setdefault(z['row']['inode'],[]).append(p)
for p,z in new.items():new_inode.setdefault(z['row']['inode'],[]).append(p)
rows=[];proven=set();total=0;unchanged_bytes=0
for p,z in new.items():
 q=z['row']
 if q['kind']!=0x8000:continue
 if q['inode'] not in proven:total+=q['size']
 candidate=old.get(p)
 if candidate is None and q['inode'] in old_inode:
  cp=old_inode[q['inode']][0];candidate=old[cp]
 else:cp=p if candidate else None
 proof=False
 if candidate and candidate['row']['kind']==0x8000 and candidate['row']['size']==q['size'] and candidate['mapping']==z['mapping']:
  touched=any(k in changed for _,phys,n,zero in z['mapping'] if not zero for k in range(phys,phys+n))
  proof=not touched
  if proof:assert candidate['row']['sha']==q['sha']
 if proof and q['inode'] not in proven:unchanged_bytes+=q['size'];proven.add(q['inode'])
 rows.append(dict(path=p,old_candidate=cp,inode=q['inode'],size=q['size'],logical_same=bool(candidate and candidate['row'].get('sha')==q['sha']),mapping_same=bool(candidate and candidate['mapping']==z['mapping']),metadata_xattr_same=bool(candidate and candidate['attr']==z['attr']),proven_without_data_hash=proof))
ranges=[]
for k in sorted(changed):
 if ranges and ranges[-1][0]+ranges[-1][1]==k:ranges[-1][1]+=1
 else:ranges.append([k,1])
print(json.dumps(dict(base_sha=m['source_sha'],updated_sha=m['wire_sha'],changed_blocks=len(changed),changed_bytes=len(changed)*x.bs,changed_runs=ranges,added=sorted(set(new)-set(old)),removed=sorted(set(old)-set(new)),inode_aliases_before=old_inode,inode_aliases_after=new_inode,rows=rows,unique_logical_bytes=total,proven_unchanged_bytes=unchanged_bytes),indent=2))
