#!/usr/bin/env python3
"""Generate explicit audit-only changes-only v3 residual preview."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
lib=Path(sys.argv[2]).read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
a='func (s *Store) exportDeltaMode(baseID, targetID string, w io.Writer, compress, changesOnly bool) (BundleStats, error) {'
edit(a,lib+'\n'+a+'''
 return s.exportDeltaPreview173(baseID,targetID,w,compress,changesOnly,false)
}

func(s *Store) exportDeltaPreview173(baseID,targetID string,w io.Writer,compress,changesOnly,residual bool)(BundleStats,error){''')
edit('if h.version != deltaFormatVersion && h.version != deltaChangesVersion {','if h.version != deltaFormatVersion && h.version != deltaChangesVersion && h.version != deltaResidualVersion173 {')
edit('version, frame, refs := uint16(deltaFormatVersion), tp.frame, tp.refs','''var sketch173 []deltaSketch173
 if residual&&changesOnly&&cnt.payloadChunks>0{sketch173=s.deltaBaseSketch173(bp)}
 version, frame, refs := uint16(deltaFormatVersion), tp.frame, tp.refs''')
edit('version = deltaChangesVersion\n\t\tpatch := buildSnapshotDelta(bp, tp)', '''version = deltaChangesVersion
  if len(sketch173)>0{version=deltaResidualVersion173}
  patch := buildSnapshotDelta(bp, tp)''')
i=s.index('func(s *Store) exportDeltaPreview173')
j=s.index('// exportDeltaFile writes',i)
f=s[i:j]
a='payload, codec := comp.encode(data)'
assert f.count(a)==1
f=f.replace(a,a+'\n if b:=priceDeltaResidual173(sketch173,data,len(payload));b!=nil{payload,codec=b,deltaResidualCodec173}',1)
assert f.count('if codec == bundleCodecDeflate {')==1
f=f.replace('if codec == bundleCodecDeflate {','if codec == bundleCodecDeflate||codec==deltaResidualCodec173 {',1)
s=s[:i]+f+s[j:]
i=s.index('type deltaSink struct {')
j=s.index('\n}',i)
s=s[:j]+'\n baseData173 func([32]byte,uint32)([]byte,error)'+s[j:]
i=s.index('func readDeltaBundleWithBase(')
j=s.index('func inspectDeltaHeader',i)
f=s[i:j]
assert f.count('hdr.version == deltaChangesVersion')==3
f=f.replace('hdr.version == deltaChangesVersion','(hdr.version == deltaChangesVersion || hdr.version == deltaResidualVersion173)')
a='if err := checkDeltaLengths(codec, stored, logical); err != nil {\n\t\t\treturn BundleStats{}, bundleErr("chunk %x: %v", sum, err)\n\t\t}'
assert f.count(a)==1
f=f.replace(a,'''if codec==deltaResidualCodec173{
  if hdr.version!=deltaResidualVersion173||stored<1||stored>=logical||logical>cdcMaxChunkSize{return BundleStats{},bundleErr("invalid residual record lengths or version")}
 }else '''+a)
a='data, err := decodePackPayload(codec, payload[:stored], logical, sum, decoded)'
assert f.count(a)==1
f=f.replace(a,'''var data []byte
  if codec==deltaResidualCodec173{data,err=decodeDeltaResidual173(payload[:stored],logical,sum,base,sink.baseData173,decoded)
  }else{data,err=decodePackPayload(codec,payload[:stored],logical,sum,decoded)}''')
a='if codec == bundleCodecDeflate {'
assert f.count(a)==1
f=f.replace(a,'if codec==bundleCodecDeflate||codec==deltaResidualCodec173 {')
s=s[:i]+f+s[j:]
i=s.index('func inspectDeltaHeader(')
j=s.index('func verifyDeltaFile',i)
f=s[i:j]
a='hdr.version == deltaChangesVersion'
assert f.count(a)==1
f=f.replace(a,a+' || hdr.version == deltaResidualVersion173')
s=s[:i]+f+s[j:]
a='baseManifest: store.readBundleManifest,'
edit(a,a+'\n baseData173:func(sum [32]byte,n uint32)([]byte,error){return store.verifyDeltaBaseData173(sum,n,&handles)},')
a='baseManifest: s.readBundleManifest,'
edit(a,a+'\n baseData173:func(sum [32]byte,n uint32)([]byte,error){return s.verifyDeltaBaseData173(sum,n,&handles)},')
sys.stdout.write(s)
