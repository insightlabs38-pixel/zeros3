import collections,hashlib,json,pathlib,struct,sys
import laspy,numpy as np
root=pathlib.Path(sys.argv[1]);prior=pathlib.Path(sys.argv[2]);out=pathlib.Path(sys.argv[3]);out.mkdir(exist_ok=True)
def sha(b):return hashlib.sha256(b).hexdigest()
m=json.loads(pathlib.Path('studies/4263/out/source.json').read_text());source=next(x for x in m if x['file'].endswith('.las'));wdp=next(x for x in m if x['file'].endswith('.wdp'))
p=root/source['file'];raw=p.read_bytes();wave=(root/wdp['file']).read_bytes();assert sha(raw)==source['sha'] and sha(wave)==wdp['sha']
reserved,user,ident,size,desc=struct.unpack('<H16sHQ32s',wave[:60]);assert reserved==0 and user.rstrip(b'\0')==b'LASF_Spec' and ident==65535 and size+60==len(wave)
d=laspy.read(p);off=d.header.offset_to_point_data;width=d.point_format.size;n=d.header.point_count;fmt=d.point_format.id
assert fmt==9 and n==2535 and off+n*width==len(raw) and d.header.global_encoding.value&6==4
pos=int.from_bytes(raw[94:96],'little');nv=int.from_bytes(raw[100:104],'little');metadata={}
for _ in range(nv):
 ln=int.from_bytes(raw[pos+20:pos+22],'little');user=raw[pos+2:pos+18].rstrip(b'\0');record=int.from_bytes(raw[pos+18:pos+20],'little')
 if user==b'LASF_Spec' and 100<=record<=354:
  b=raw[pos+54:pos+54+ln];assert ln==26 and record-99 not in metadata
  bits,comp,samples,spacing,gain,offset=struct.unpack('<BBIIdd',b)
  metadata[record-99]=dict(index=record-99,bits=bits,compression=comp,samples=samples,spacing=spacing,gainBits=b[10:18].hex(),offsetBits=b[18:26].hex(),rawSHA=sha(b))
 pos+=54+ln
for v in d.header.vlrs:
 if v.user_id=='LASF_Spec' and 100<=v.record_id<=354:assert sha(v.record_data_bytes())==metadata[v.record_id-99]['rawSHA']
rows=[];seen=set()
for i in range(n):
 ix,at,z=struct.unpack_from('<BQI',raw,off+i*width+30)
 assert (ix,at,z)==(int(d.wavepacket_index[i]),int(d.wavepacket_offset[i]),int(d.wavepacket_size[i]))
 q=metadata[ix];assert ix>0 and q['compression']==0 and q['bits']==16 and z==q['samples']*2 and 60<=at<=len(wave)-z
 packet=wave[at:at+z];samples=struct.unpack('<'+'H'*q['samples'],packet);assert np.array_equal(np.asarray(samples,dtype='<u2'),np.frombuffer(packet,dtype='<u2'))
 k=(ix,at,z);seen.add(k);sel=sorted(set([0,q['samples']//2,q['samples']-1]));ss=[dict(index=j,raw=packet[2*j:2*j+2].hex(),sample=samples[j]) for j in sel]
 rows.append(dict(ordinal=i,index=ix,offset=at,size=z,packetSHA=sha(packet),sampleControls=ss))
# External canonical original source and controlled internal EVLR representation.
internal=bytearray(raw);struct.pack_into('<H',internal,6,(int.from_bytes(internal[6:8],'little')&~4)|2);struct.pack_into('<Q',internal,227,len(raw));struct.pack_into('<Q',internal,235,len(raw));struct.pack_into('<I',internal,243,1);internal+=wave
ip=out/'internal.las';ip.write_bytes(internal);v=laspy.read(ip);assert v.points.array.tobytes()==d.points.array.tobytes()
assert v.header.global_encoding.value&6==2 and v.header.start_of_waveform_data_packet_record==len(raw)
# Actual earlier physically parseable fixture with dangling packet references,
# and actual missing external companion remain explicitly unproved.
missing=[]
for name in ('simple1_3.las','fullwave.laz'):
 q=prior/name;a=laspy.read(q);r=q.read_bytes();flag=a.header.global_encoding.value&6;w=a.header.start_of_waveform_data_packet_record
 count=int(a.header.point_count);refs=list(zip(map(int,a.wavepacket_index),map(int,a.wavepacket_offset),map(int,a.wavepacket_size)))
 invalid=sum(at<60 or at+z>len(r)-w for ix,at,z in refs if ix and w)
 missing.append(dict(file=name,sha=sha(r),flag=flag,internalOffset=w,points=count,invalidPhysicalPacketRefs=invalid if w else None,declaredExternalMissing=bool(flag&4 and not w),uniqueRefs=len(set(refs))))
print(json.dumps(dict(source=source,wdp=wdp,version='1.4',format=fmt,points=n,pointOffset=off,width=width,descriptors=list(metadata.values()),activeDescriptors=sorted({r['index'] for r in rows}),rows=rows,uniquePackets=len(seen),uniquePacketBytes=sum(z for _,_,z in seen),referencedBytes=sum(r['size'] for r in rows),wdpPayload=size,internal=dict(file=ip.name,sha=sha(internal),size=len(internal),waveOffset=len(raw)),incompleteControls=missing),separators=(',',':')))
