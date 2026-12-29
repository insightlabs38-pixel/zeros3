import pathlib,sys,json,struct,hashlib,uuid,subprocess
base=pathlib.Path(sys.argv[1]);d=base/'zs-sif3530';tool=d/'root/usr/bin/siftool';r=json.load(open(pathlib.Path(__file__).parent.parent/'3530/out/result.json'));rows=[]
archs={'00':'unknown','01':'386','02':'amd64','03':'arm','04':'arm64','05':'ppc64','06':'ppc64le','07':'mips','08':'mipsle','09':'mips64','10':'mips64le','11':'s390x','12':'riscv64'}
sha=lambda b:hashlib.sha256(b).hexdigest()
for x in r:
 p=d/(x['Profile']+'-a.sif');b=p.read_bytes();assert len(b)==x['Size'] and sha(b)==x['SHA256']
 launch,magic,version,arch,uid,created,modified,free,total,off,descsize,data,datasize=struct.unpack_from('<32s10s3s3s16s8q',b)
 assert magic==b'SIF_MAGIC\0'and version==b'01\0'and str(uuid.UUID(bytes=uid))==x['ID'] and archs[arch[:2].decode()]==x['Arch']
 assert [free,total,off,descsize,data,datasize]==[x[k]for k in ['Free','Total','DescriptorOffset','DescriptorSize','DataOffset','DataSize']]
 assert descsize==total*585 and off>=128 and data>=off+descsize and data+datasize<=len(b)
 records=[];span=[];unused=[];padding=0
 for i in range(total):
  v=b[off+i*585:off+(i+1)*585];ty,used,id,group,link,offset,size,padded,ca,ma,uid,gid,name,extra=struct.unpack('<iBIII7q128s384s',v)
  assert used in (0,1)
  if used==0:unused.append(i+1);continue
  assert offset>=data and size>=0 and offset+size<=data+datasize and padded>=size and offset-(padded-size)>=data
  name=name.rstrip(b'\0').decode();data_hash=sha(b[offset:offset+size]);e=next(z for z in x['Items']if z['ID']==id)
  assert (ty,id,group&0x0fffffff,link&0x0fffffff,bool(link&0xf0000000),offset,size,name,data_hash)==(e['Type'],e['ID'],e['Group'],e['Link'],e['LinkGroup'],e['Offset'],e['Size'],e['Name'],e['SHA256'])
  if ty==0x4004:
   fs,part,arch=struct.unpack_from('<ii3s',extra);assert fs==e['FSType']and part==e['PartType']and archs[arch[:2].decode()]==e['Arch']
  padding+=padded-size;span.append((offset,offset+size));records.append(dict(id=id,slot=i+1,type=ty,offset=offset,size=size,padded=padded,group=e['Group'],link=e['Link'],link_group=e['LinkGroup'],sha256=data_hash))
  # CLI is a separate official reader over each exact data object.
  dump=subprocess.check_output([str(tool),'dump',str(id),str(p)]);assert sha(dump)==data_hash
 assert len(unused)==free and len(records)==len(x['Items']);span.sort();assert all(span[i][1]<=span[i+1][0]for i in range(len(span)-1))
 live=sum(z['size']for z in records);rows.append(dict(profile=x['Profile'],source_sha=x['SHA256'],objects=len(records),unused=unused,live_payload_bytes=live,declared_data_bytes=datasize,live_padding_bytes=padding,uncovered_data_bytes=datasize-live-padding,records=records))
print(json.dumps(rows,indent=2))
