"""Independent upstream ReFS unit-block structural and FSRS checksum receipts."""
import pathlib,struct,json,hashlib
root=pathlib.Path('studies/4680/fixtures');inventory=json.load(open('studies/4680/out/acquire.txt'));expected={a['file']:a['sha'] for r in inventory['rows'] for a in r['arrays']};sha=lambda z:hashlib.sha256(z).hexdigest();u16=lambda z,p:struct.unpack_from('<H',z,p)[0];u32=lambda z,p:struct.unpack_from('<I',z,p)[0];u64=lambda z,p:struct.unpack_from('<Q',z,p)[0]
def data(name):
 p=root/(name+'.bin');b=p.read_bytes();assert sha(b)==expected[p.name];return b
def header(b,version):
 if version==1:assert len(b)>=48;return dict(version=1,bytes=48,blocks=[u64(b,0)],opaqueSHA=sha(b[8:48]),sha=sha(b[:48]))
 assert version==3 and len(b)>=80 and b[:4] in (b'SUPB',b'CHKP',b'MSB+');return dict(version=3,bytes=80,signature=b[:4].decode(),blocks=[u64(b,32+8*i) for i in range(4)],opaqueSHA=sha(b[4:32]+b[64:80]),sha=sha(b[:80]))
def reference(b,v):
 base=8 if v==1 else 32;assert len(b)>=base+8;kind=b[base+2];off=b[base+3];n=u16(b,base+4);assert kind in (1,2) and n==(4 if kind==1 else 8) and off>=8 and base+off+n<=len(b)
 return dict(blocks=[u64(b,8*i) for i in range(base//8)],checksumType=kind,checksumOffset=off,checksumBytes=n,checksum=b[base+off:base+off+n].hex(),slotBytes=len(b),slotSHA=sha(b),trailingSHA=sha(b[base+off+n:]))
b=data('fsrefs_test_volume_header_data1');length=u16(b,20);assert len(b)==512 and b[3:11]==b'ReFS\0\0\0\0' and b[16:20]==b'FSRS' and length==512;c=0
for i in range(3,length):
 if i not in (22,23):c=(((c&1)<<15)+(c>>1)+b[i])&0xffff
assert c==u16(b,22);sector=u32(b,32);spc=u32(b,36);version=b[40];volume=(u64(b,24)+1)*sector;assert volume==1006633472 and version==1
volume=dict(sha=sha(b),recognitionLength=length,recognitionChecksum=c,rawSectorField=u64(b,24),volumeBytes=volume,sectorBytes=sector,sectorsPerCluster=spc,clusterBytes=sector*spc,metadataBytes=16384,major=version,minor=b[41],serial=u64(b,56),containerRaw=u64(b,64))
rows=[]
for i,v in ((1,1),(2,3)):
 suffix=str(i);sup=data('fsrefs_test_superblock_data'+suffix);cp=data('fsrefs_test_checkpoint_data'+suffix);hdr=data('fsrefs_test_metadata_block_header_data'+suffix);ref=data('fsrefs_test_block_reference_data'+suffix);hs=header(sup,v);hc=header(cp,v);hh=header(hdr,v);n=hs['bytes'];assert hh==hs
 at,count,so,sz=[u32(sup,n+x) for x in (32,36,40,44)];assert count==2 and at>=n+48 and at+count*8<=so and so+sz<=len(sup);refs=[u64(sup,at+8*j) for j in range(count)];sr=reference(sup[so:so+sz],v);assert sr['blocks']==hs['blocks'] and sr['slotSHA']!=sha(b'')
 selfOff,selfSize=u32(cp,n+8),u32(cp,n+12);major,minor=u16(cp,n+4),u16(cp,n+6);assert major==v and selfOff+selfSize<=len(cp);cr=reference(cp[selfOff:selfOff+selfSize],v);assert cr['blocks']==hc['blocks'] and hc['blocks'][0] in refs
 trailer=n+16;countOffset=24 if v==1 else 48;count=u32(cp,trailer+countOffset);array=trailer+countOffset+4;assert array+4*count<=selfOff;offsets=[u32(cp,array+4*j) for j in range(count)];trees=[]
 for j,off in enumerate(offsets):
  end=offsets[j+1] if j+1<len(offsets) else off+selfSize;assert off>=selfOff+selfSize and end>off and end<=len(cp);trees.append(dict(offset=off,reference=reference(cp[off:end],v)))
 rows.append(dict(version=v,header=hh,reference=reference(ref,v),superblock=dict(sha=sha(sup),header=hs,volumeID=sup[n:n+16].hex(),checkpointOffsets=refs,selfOffset=so,selfReference=sr),checkpoint=dict(sha=sha(cp),header=hc,major=major,minor=minor,selfOffset=selfOff,selfReference=cr,trees=trees)))
b=data('fsrefs_test_data_run_data1');run=dict(sha=sha(b),logicalBlock=u64(b,0),blocks=u64(b,8),physicalBlock=u64(b,16),opaque=u64(b,24))
print(json.dumps(dict(volume=volume,rows=rows,dataRun=run),separators=(',',':')))
