import pathlib,sys,json,hashlib
base=pathlib.Path(sys.argv[1]);d=base/'zs-verity3476';manifest=json.load(open(pathlib.Path(__file__).resolve().parent.parent/'3476/out/result.json'));out=[]
for m in manifest['rows']:
 p=base/m['data'];hfile=d/m['hash_file'];data=p.read_bytes();wire=hfile.read_bytes();db,hb=m['data_block'],m['hash_block'];salt=b''if m['salt']=='-'else bytes.fromhex(m['salt']);digest=lambda b:hashlib.sha256(salt+b).digest();fan=hb//32
 leaves=[digest(data[i:i+db])for i in range(0,len(data),db)];levels=[];n=leaves
 while len(n)>1:
  blocks=[b''.join(n[i:i+fan]).ljust(hb,b'\0')for i in range(0,len(n),fan)];levels.append(blocks);n=[digest(x)for x in blocks]
 root=n[0];actual=b''.join(block for level in reversed(levels)for block in level);assert actual==wire and root.hex()==m['root_hash']
 offsets=[];at=0
 for level in reversed(levels):offsets.insert(0,at);at+=len(level)*hb
 samples=[]
 for i in sorted(set([0,len(leaves)//2,len(leaves)-1,min(len(leaves)-1,fan-1),min(len(leaves)-1,fan)])):
  proof=digest(data[i*db:(i+1)*db]);j=i;seen=[]
  for level,offset in enumerate(offsets):
   index=j//fan;slot=j%fan;pos=offset+index*hb;b=wire[pos:pos+hb];assert b[slot*32:(slot+1)*32]==proof;proof=digest(b);j=index;seen.append(pos)
  assert proof==root;samples.append(dict(block=i,proof_blocks=seen,logical_sha=hashlib.sha256(data[i*db:(i+1)*db]).hexdigest()))
 out.append(dict(name=m['name'],salt=m['salt'],level_counts=[len(x)for x in levels],level_offsets=offsets,root=root.hex(),wire_sha=hashlib.sha256(actual).hexdigest(),samples=samples))
print(json.dumps(dict(rows=out),indent=2))
