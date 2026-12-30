import pathlib,sys,json,struct,hashlib,ctypes as c
root=pathlib.Path(sys.argv[1]);sha=lambda p:hashlib.sha256(p).hexdigest();U=c.c_uint32;Q=c.c_uint64;I=c.c_int32;B=c.c_uint8;T=c.c_int64
class Check(c.LittleEndianStructure):_fields_=[('redo',Q),('timeline',U),('prev',U),('full',B),('wal',I),('nextXid',Q),('nextOid',U),('nextMulti',U),('nextOffset',U),('oldestXid',U),('oldestXidDB',U),('oldestMulti',U),('oldestMultiDB',U),('time',T),('oldestCommit',U),('newestCommit',U),('oldestActive',U)]
class Ctrl(c.LittleEndianStructure):_fields_=[('system',Q),('version',U),('catalog',U),('state',I),('time',T),('checkpoint',Q),('copy',Check),('unlogged',Q),('minRecovery',Q),('recoveryTLI',U),('backupStart',Q),('backupEnd',Q),('backupRequired',B),('wal',I),('walHints',B),('connections',I),('workers',I),('senders',I),('prepared',I),('locks',I),('commitTS',B),('align',U),('float',c.c_double),('block',U),('relseg',U),('walBlock',U),('walSeg',U),('name',U),('keys',U),('toast',U),('lo',U),('float8',B),('checksums',U),('nonce',B*32),('crc',U)]
def crc32c(p):
 c=0xffffffff
 for b in p:
  c^=b
  for _ in range(8):c=(c>>1)^((c&1)*0x82f63b78)
 return c^0xffffffff
def lsn(a):
 hi,lo=a.split('/');return int(hi,16)<<32|int(lo,16)
out=[]
for a in json.load(open('studies/4822/out/source.json')):
 d=root/a['stage'];m={x['file']:x for x in a['files']}
 for f,x in m.items():assert sha((d/f).read_bytes())==x['sourceSHA']
 p=(d/'control.bin').read_bytes();o=dict(x.split(':',1) for x in (d/'oracle.txt').read_text().splitlines() if ':' in x);o={k.strip():v.strip() for k,v in o.items()};x=Ctrl.from_buffer_copy(p);assert len(p)==8192 and c.sizeof(Check)==88 and Ctrl.crc.offset==288 and crc32c(p[:288])==x.crc
 fields=dict(system=x.system,version=x.version,catalog=x.catalog,state=x.state,checkpoint=x.checkpoint,redo=x.copy.redo,timeline=x.copy.timeline,prevTimeline=x.copy.prev,nextXID=x.copy.nextXid,nextOID=x.copy.nextOid,align=x.align,block=x.block,relseg=x.relseg,walBlock=x.walBlock,walSeg=x.walSeg,toast=x.toast,checksums=x.checksums,crc=x.crc)
 for k,key in [('system','Database system identifier'),('version','pg_control version number'),('catalog','Catalog version number'),('timeline',"Latest checkpoint's TimeLineID"),('prevTimeline',"Latest checkpoint's PrevTimeLineID"),('nextOID',"Latest checkpoint's NextOID"),('align','Maximum data alignment'),('block','Database block size'),('relseg','Blocks per segment of large relation'),('walBlock','WAL block size'),('walSeg','Bytes per WAL segment'),('toast','Maximum size of a TOAST chunk'),('checksums','Data page checksum version')]:assert fields[k]==int(o[key]),(k,o[key],fields[k])
 assert fields['checkpoint']==lsn(o['Latest checkpoint location']);assert fields['redo']==lsn(o["Latest checkpoint's REDO location"]);epoch,low=o["Latest checkpoint's NextXID"].split(':');assert fields['nextXID']==(int(epoch)<<32|int(low));assert x.state==1 and o['Database cluster state']=='shut down';assert x.float==1234567.0
 out.append(dict(stage=a['stage'],sourceSHA=sha(p),sourceBytes=len(p),**fields))
assert out[0]['system']==out[1]['system']!=out[2]['system']==out[3]['system'];assert out[0]['checkpoint']<out[1]['checkpoint'] and out[2]['checkpoint']<out[3]['checkpoint']
print(json.dumps(out,separators=(',',':')))
