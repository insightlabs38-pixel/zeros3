import pathlib,sys,json,hashlib,struct,importlib.util
import pyorc,pyarrow.orc as orc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('int4074',base/'4074/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);j=x.j;m=x.m
def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True);t,digest=x.s.table();orig=t.to_pylist();rows=[]
 for k,a in enumerate(orig):
  v=a['size'];n=a['stats']['lines'];rows.append((None if k%13==0 else v%65536-32768,None if k%17==0 else (n*65537-100000000+(1<<31))%(1<<32)-(1<<31),[-(1<<63),(1<<63)-1,v,-v,0][k%5],None))
 schema='struct<s:smallint,i:int,l:bigint,absent:bigint>';names=['s','i','l','absent'];out=[]
 for stride in (0,1000):
  for codec in ('NONE','ZSTD'):
   p=root/f'mixed-{stride}-{codec}.orc'
   with p.open('wb')as f:
    with pyorc.Writer(f,schema,stripe_size=65536,row_index_stride=stride,compression=getattr(pyorc.CompressionKind,codec),compression_block_size=4096,memory_block_size=4096)as w:w.writerows(rows)
   with p.open('rb')as f:assert list(pyorc.Reader(f))==rows
   got=orc.ORCFile(p).read().to_pylist();want=[dict(zip(names,v))for v in rows];assert got==want,(p.name,next((i,a,b)for i,(a,b)in enumerate(zip(got,want))if a!=b))
   info=j.inspect(p);raw=p.read_bytes();cases=[];first=0
   for si,st in enumerate(info['stripes']):
    nr=st['rows']
    for c in range(1,5):
     for g,a in enumerate(range(0,nr,stride or nr)):
      n=min(stride or nr,nr-a);vals=[v[c-1]for v in rows[first+a:first+a+n]];mask=bytearray((n+7)//8);non=[]
      for k,v in enumerate(vals):
       if v is not None:mask[k//8]|=1<<(7-k%8);non.append(v)
      cases.append({'stripe':si,'column':c,'group':g,'rowStart':a,'rows':n,'nonNull':len(non),'logicalWidth':[2,4,8,8][c-1],'sha':hashlib.sha256(bytes(mask)+b''.join(struct.pack('<q',v)for v in non)).hexdigest()})
    first+=nr
   out.append({'file':p.name,'sha':info['sha'],'bytes':info['bytes'],'codec':info['compression'],'stride':stride,'cases':cases})
 print(json.dumps({'sourceManifest':digest,'files':out},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
