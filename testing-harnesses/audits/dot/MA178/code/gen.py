#!/usr/bin/env python3
"""Generate the exact portable-proof and existing-page comparison writer."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func encodeSnapshotDescriptor(')
j=s.index('// decodeSnapshotDescriptor',i)
s=s[:i]+'''func encodeSnapshotDescriptor(d snapshotDescriptorV1) ([]byte,error){
 payload,err:=snapshotPayload178(d)
 if err!=nil{return nil,err}
 return snapshotFrame178(payload),nil
}

func snapshotPayload178(d snapshotDescriptorV1)([]byte,error){
 payload,err:=json.Marshal(d)
 if err!=nil{return nil,err}
 if len(payload)>maxSnapshotPayload{return nil,fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d",len(payload),maxSnapshotPayload)}
 return payload,nil
}

func snapshotHeader178(n int)(h [snapshotHeaderSize]byte){
 copy(h[:4],snapshotMagic)
 binary.BigEndian.PutUint16(h[4:6],snapshotFormatVersion)
 binary.BigEndian.PutUint32(h[6:10],uint32(n))
 return
}

func snapshotFrame178(payload []byte)[]byte{
 h:=snapshotHeader178(len(payload))
 frame:=make([]byte,0,len(h)+len(payload)+4)
 frame=append(frame,h[:]...)
 frame=append(frame,payload...)
 return binary.BigEndian.AppendUint32(frame,crc32.Checksum(frame,castagnoliTable))
}

// Paged snapshots record the SHA of the complete portable envelope, but don't
// publish it. Form the same digest without copying the JSON into a second slice.
type snapshotPortable178 struct{payload,frame []byte}

func (p snapshotPortable178) flat()[]byte{
 if p.frame!=nil{return p.frame}
 return snapshotFrame178(p.payload)
}

func (p snapshotPortable178) sum()(sum [32]byte){
 if p.frame!=nil{return sha256.Sum256(p.frame)}
 h:=snapshotHeader178(len(p.payload))
 crc:=crc32.Update(crc32.Checksum(h[:],castagnoliTable),castagnoliTable,p.payload)
 var tail [4]byte
 binary.BigEndian.PutUint32(tail[:],crc)
 hash:=sha256.New()
 hash.Write(h[:])
 hash.Write(p.payload)
 hash.Write(tail[:])
 hash.Sum(sum[:0])
 return sum
}

'''+s[j:]
i=s.index('func (s *Store) buildSnapshotPages(')
j=s.index('// publishSnapshotFrame is',i)
f=s[i:j]
a='func (s *Store) buildSnapshotPages(d snapshotDescriptorV1, legacy []byte) ([]byte, error) {'
assert f.count(a)==1
f=f.replace(a, a+'''
 return s.buildSnapshotPages178(d,snapshotPortable178{frame:legacy})
}

func (s *Store) buildSnapshotPages178(d snapshotDescriptorV1, portable snapshotPortable178)([]byte,error){
''',1)
assert f.count('return legacy, nil')==2
f=f.replace('return legacy, nil','return portable.flat(),nil')
a='b := newMetadataTree(key, func(sum [32]byte, body []byte) error {'
assert f.count(a)==1
f=f.replace(a,'''// Existing page bytes are still compared exactly; only scratch is shared.
 var compare bytes.Buffer
 '''+a,1)
a='prior, err := readBoundedFile(path, metaPageLimit)'
assert f.count(a)==1
f=f.replace(a,'prior,err:=readSnapshotOwned113(path,metaPageLimit,&compare)')
assert f.count('legacy: sha256.Sum256(legacy)')==1
f=f.replace('legacy: sha256.Sum256(legacy)','legacy:portable.sum()')
a='''data, err := encodeSnapshotDescriptor(d)
	if err != nil {
		return err
	}
	if s.writeSnapshotPages {
		data, err = s.buildSnapshotPages(d, data)
		if err != nil {
			return err
		}
	}'''
assert f.count(a)==1
f=f.replace(a,'''var data []byte
 var err error
 if s.writeSnapshotPages{
  var payload []byte
  payload,err=snapshotPayload178(d)
  if err==nil{ data,err=s.buildSnapshotPages178(d,snapshotPortable178{payload:payload}) }
 }else{data,err=encodeSnapshotDescriptor(d)}
 if err!=nil{return err}''')
s=s[:i]+f+s[j:]
sys.stdout.write(s)
