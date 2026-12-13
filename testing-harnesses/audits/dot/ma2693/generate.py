from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(s,a,b):
 assert s.count(a)==1,a
 return s.replace(a,b)
def body(t,name):
 a=t.index('func '+name+'('); b=t.index('\n}\n',a)+3
 return t[a:b]
original=[]
for base,new in [('planBundleSnapshotFrame','ma2693OldPlan'),('writeBundleManifestRecords','ma2693OldEmit')]:
 stock=body(s,'(s *Store) '+base)
 original.append(one(stock,'func (s *Store) '+base+'(','func (s *Store) '+new+'('))
v=body(s,'(s *Store) planBundleSnapshotFrame')
new=one(v,'''	for _, r := range sp.refs {
		_, m, err := s.readBundleManifest(r)
		if err != nil {
			return sp, err
		}
		if sp.plan, err = appendManifestChunks(sp.plan, m); err != nil {
			return sp, err
		}
	}''','''	var h = packHandles{scratch: true}
	defer h.close()
	for _, r := range sp.refs {
		if _, err = s.readStoredBundleRows(r, &h, &sp.plan); err != nil {
			return sp, err
		}
	}''')
s=one(s,v,new)
v=body(s,'(s *Store) writeBundleManifestRecords')
new=one(v,'''	for _, r := range refs {
		data, _, err := s.readBundleManifest(r)''','''	var h = packHandles{scratch: true}
	defer h.close()
	rec := make([]byte, bundleManifestHdr)
	for _, r := range refs {
		data, err := s.readStoredBundleRows(r, &h, nil)''')
new=one(new,'\t\trec := make([]byte, bundleManifestHdr)\n','')
new=one(new,'\t\tcopy(rec, r.uuid)','\t\tclear(rec[:36])\n\t\tcopy(rec, r.uuid)')
s=one(s,v,new)
place=s.index('func (s *Store) writeBundleManifestRecords')
start=s.rindex('// writeBundleManifestRecords',0,place)
s=s[:start]+'''// readStoredBundleRows proves the same stored manifest as readBundleManifest,
// but uses the raw binary chunk rows when a full manifest is not required.
// Returned packed data may alias h's scratch and is valid until its next read.
func (s *Store) readStoredBundleRows(ref bundleManifestRef, h *packHandles, plan *[]bundleChunkDesc) ([]byte, error) {
	data, proven, err := s.loadManifestBytesV(ref.uuid, ref.sha, h)
	if err != nil {
		return nil, manifestUnavailable(err)
	}
	var m manifestV1
	var rows []byte
	wire := isBinaryManifest(data)
	if wire {
		m, rows, err = decodeBinaryManifestRows(data, false)
	} else {
		err = unmarshalManifest(data, &m)
	}
	if err != nil {
		return nil, manifestUnavailable(fmt.Errorf("manifest %s is corrupt: %w", ref.uuid, err))
	}
	if len(data) > maxBundleManifest {
		return nil, bundleErr("manifest %s of %d bytes is too large for a bundle", ref.uuid, len(data))
	}
	if !proven && sha256.Sum256(data) != ref.sha {
		return nil, bundleErr("manifest %s does not match its recorded sha256", ref.uuid)
	}
	if !wire {
		_, err = validateBundleManifestPlan(ref.uuid, m, plan)
		return data, err
	}
	if m.ManifestUUID != ref.uuid {
		return nil, bundleErr("manifest record %s contains manifest %s", ref.uuid, m.ManifestUUID)
	}
	if plan != nil {
		if len(rows)/manifestBinChunk > maxBundleChunkOccurrences-len(*plan) {
			return nil, bundleErr("snapshot references more than %d chunk occurrences", maxBundleChunkOccurrences)
		}
		p := *plan
		for i:=0; i<len(rows); i+=manifestBinChunk {
			r := rows[i:i+manifestBinChunk]
			p=append(p,bundleChunkDesc{sha:[32]byte(r[:sha256.Size]),length:binary.LittleEndian.Uint32(r[sha256.Size:])})
		}
		*plan=p
	}
	return data,nil
}

'''+s[start:]
Path(sys.argv[2]).write_text(s)
Path(sys.argv[3]).write_text('package main\nimport("encoding/binary";"io")\n'+'\n'.join(original))
