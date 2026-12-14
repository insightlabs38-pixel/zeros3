from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i,j=s.index("func (s *Store) ma3003CompactBundlePlan("),s.index("type ma3003PlanRows struct")
q=s[i:j]
m='''	for _, r := range sp.refs {
		_, m, err := s.readBundleManifest(r)'''
assert q.count(m)==1
q=q.replace(m,'''	var h = packHandles{scratch:true}
	defer h.close()
	for _, r := range sp.refs {
		if ma3006Binary.Load() {
			if err:=s.ma3006ReadPlanRows(r,&h,&builder);err!=nil{return sp,err}
			continue
		}
		_, m, err := s.readBundleManifest(r)''')
q+='''
var ma3006Binary atomic.Bool

// ma3006ReadPlanRows keeps the complete raw SHA proof and the
// portable bundle's validation rules; it avoids owning binary rows.
func (s *Store) ma3006ReadPlanRows(r bundleManifestRef,h *packHandles,p *ma3003PlanRows) error {
	data,err:=s.loadManifestBytesH(r.uuid,r.sha,h)
	if err!=nil{return manifestUnavailable(err)}
	if isBinaryManifest(data) {
		m,rows,err:=decodeBinaryManifestRows(data,false)
		if err!=nil{return manifestUnavailable(fmt.Errorf("manifest %s is corrupt: %w",r.uuid,err))}
		if len(data)>maxBundleManifest{return bundleErr("manifest %s of %d bytes is too large for a bundle",r.uuid,len(data))}
		if sha256.Sum256(data)!=r.sha{return bundleErr("manifest %s does not match its recorded sha256",r.uuid)}
		if m.ManifestUUID!=r.uuid{return bundleErr("manifest record %s contains manifest %s",r.uuid,m.ManifestUUID)}
		n:=len(rows)/manifestBinChunk
		if p.occurrences+n>maxBundleChunkOccurrences{return bundleErr("snapshot references more than %d chunk occurrences",maxBundleChunkOccurrences)}
		p.occurrences+=n
		for i:=0;i<len(rows);i+=manifestBinChunk {
			row:=rows[i:i+manifestBinChunk]
			p.feed(bundleChunkDesc{sha:[32]byte(row[:sha256.Size]),length:binary.LittleEndian.Uint32(row[sha256.Size:])})
		}
		return nil
	}
	var m manifestV1
	if err:=unmarshalManifest(data,&m);err!=nil{return manifestUnavailable(fmt.Errorf("manifest %s is corrupt: %w",r.uuid,err))}
	if len(data)>maxBundleManifest{return bundleErr("manifest %s of %d bytes is too large for a bundle",r.uuid,len(data))}
	if _,err:=parseBundleManifest(r.uuid,data,r.sha);err!=nil{return err}
	return p.appendManifest(m)
}

'''
s=s[:i]+q+s[j:]
i=s.index("func (p *ma3003PlanRows) appendManifest(")
j=s.index("func ma3005UseMap(",i)
p=s[i:j]
m='''		p.add(bundleChunkDesc{sha: sha, length: uint32(c.Length)})
		if !p.tried && len(p.rows) >= 8192 {'''
assert p.count(m)==1
start=p.index(m); end=p.rindex('\n\t}\n\treturn nil')
body=p[start:end].replace('p.add(bundleChunkDesc{sha: sha, length: uint32(c.Length)})','p.add(d)',1)
p=p[:start]+'''		p.feed(bundleChunkDesc{sha:sha,length:uint32(c.Length)})
	}
	return nil
}

func (p *ma3003PlanRows) feed(d bundleChunkDesc) {
'''+body+'\n}\n\n'
Path(sys.argv[2]).write_text(s[:i]+p+s[j:])
