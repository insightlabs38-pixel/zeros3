"""Independent plaintext DuckDB v1.5/v2.0 header, checkpoint and free-list proof."""
import pathlib,sys,hashlib,json,struct,functools,operator
root=pathlib.Path(sys.argv[1]);src=json.load(open('studies/4717/out/source.json'))['rows'];sha=lambda b:hashlib.sha256(b).hexdigest();mask=(1<<64)-1;INVALID=mask
def checksum(p):
 assert len(p)%8==0
 return functools.reduce(operator.xor,((x[0]*0xbf58476d1ce4e5b9)&mask for x in struct.iter_unpack('<Q',p)),5381)
def u(b,at=0):return struct.unpack_from('<Q',b,at)[0]
out=[]
for x in src:
 z=(root/x['file']).read_bytes();assert sha(z)==x['sourceSHA'];hs=[z[i*4096:(i+1)*4096] for i in range(3)];assert all(u(h)==checksum(h[8:]) for h in hs);h=hs[0];assert h[8:12]==b'DUCK';mv=u(h,12);flags=struct.unpack_from('<4Q',h,20);assert flags==(0,0,0,0);version=h[52:84].split(b'\0')[0].decode();git=h[84:116].split(b'\0')[0].decode();headers=[dict(zip(('iteration','meta','free','count','alloc','vector','storage'),struct.unpack_from('<7Q',h,8)))|dict(index=i,sha=sha(h)) for i,h in enumerate(hs[1:])]
 active=max(headers,key=lambda a:(a['iteration'],a['index']));bs=active['alloc'];count=active['count'];assert bs==x['blockSize'] and active['vector']==2048 and len(z)==12288+count*bs;assert (mv,active['storage'])==(68,7) if x['storage']=='v1.5.0' else (999,69)
 db=next(a for a in x['dbsize'] if a['database_name']=='d');assert count==db['total_blocks'] and bs==db['block_size'];blocks=[z[12288+i*bs:12288+(i+1)*bs] for i in range(count)];check=[u(b)==checksum(b[8:]) for b in blocks];slot=((bs-8)//64)//8*8
 def chain(ptr):
  seen=set();pieces=[];rr=[]
  while ptr!=INVALID:
   j=ptr&((1<<56)-1);idx=ptr>>56;assert j<count and idx<64 and ptr not in seen and check[j];seen.add(ptr);p=blocks[j][8+idx*slot:8+(idx+1)*slot];assert len(p)==slot;nextptr=u(p);rr.append(dict(pointer=ptr,block=j,slot=idx,next=nextptr,sha=sha(p)));pieces.append(p[8:]);ptr=nextptr
  return b''.join(pieces),rr
 _,root_chain=chain(active['meta']);free_data,free_chain=chain(active['free']);at=0
 def get():
  global at
  n=u(free_data,at);at+=8;return n
 n=get();assert n<=count;free=[get() for _ in range(n)];assert len(set(free))==n and all(j<count for j in free) and n==db['free_blocks'];multi=[]
 n=get();assert n<=count
 for _ in range(n):
  j=get();c=struct.unpack_from('<I',free_data,at)[0];at+=4;assert j<count and c>=2;multi.append(dict(block=j,count=c))
 metadata=[];n=get();assert n<=count
 for _ in range(n):j=get();bitmap=get();assert j<count;metadata.append(dict(block=j,freeSlots=bitmap))
 # Physical data blocks referenced by actual external storage_info. Constant
 # segments and nonpersistent entries have no source block.
 selected=set()
 for a in x['fact']+x['source']:
  if a['block_id'] is not None and a['block_id']>=0:selected.add(a['block_id'])
  selected.update(b for b in a['additional_block_ids'] if b>=0)
 md={a['block'] for a in metadata}
 assert all(j<count and check[j] for j in selected|md) and not set(free)&(selected|md)
 assert all(v['block'] in md and not ((next(a['freeSlots'] for a in metadata if a['block']==v['block'])>>v['slot'])&1) for v in root_chain+free_chain)
 assert db['used_blocks']+db['free_blocks']==count
 out.append(dict(profile=x['profile'],sourceSHA=x['sourceSHA'],mainVersion=mv,libraryVersion=version,git=git,headers=headers,active=active['index'],allocationBytes=bs,slotBytes=slot,sourceBlocks=count,checksumValid=sum(check),freeBlocks=free,multiUse=multi,metadata=metadata,rootChain=root_chain,freeChain=free_chain,freeMetadataParsedBytes=at,externalSelectedBlocks=sorted(selected),unknownAllocatedBlocks=sorted(set(range(count))-set(free)-md-selected),blocks=[dict(id=i,sha=sha(b),checksumValid=check[i]) for i,b in enumerate(blocks)]))
print(json.dumps(dict(rows=out),separators=(',',':')))
