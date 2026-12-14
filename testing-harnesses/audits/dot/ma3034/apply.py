from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("var ma3031Early atomic.Bool")
b=s.index("// readBundle fully parses",a)
q=s[a:b]
q=q.replace("var ma3031Early atomic.Bool","var ma3031Early atomic.Bool\nvar ma3034Mode atomic.Int32",1)
m="rec := make([]byte, bundleManifestHdr)"
assert q.count(m)==1
q=q.replace(m,m+"\n\tvar scratch []byte\n\tmode:=ma3034Mode.Load()",1)
i=q.index('\t\tdata, err := bundleReadN(hr, int(n), "manifest "+uuid)')
j=q.index('\n\t\tif emit != nil {',i)
q=q[:i]+'''		var data []byte
		var err error
		if mode&1!=0 && n<=64<<10 {
			if cap(scratch)<int(n) {scratch=make([]byte,min(64<<10,max(int(n),2*cap(scratch))))}
			data=scratch[:n]
			err=bundleReadFull(hr,data,"manifest "+uuid)
		} else {
			data,err=bundleReadN(hr,int(n),"manifest "+uuid)
		}
		if err!=nil{return err}
		if mode&2!=0 && isBinaryManifest(data) {
			if err:=ma3034AppendBinary(uuid,data,ref.sha,p);err!=nil{return err}
		} else {
			m,err:=parseBundleManifest(uuid,data,ref.sha)
			if err!=nil{return err}
			if err=p.appendManifest(m);err!=nil{return err}
		}'''+q[j:]
q+='''
func ma3034AppendBinary(uuid string,data []byte,want [32]byte,p *bundlePlanRows) error{
	if sha256.Sum256(data)!=want{return bundleErr("manifest %s does not match its recorded sha256",uuid)}
	m,rows,err:=decodeBinaryManifestRows(data,false)
	if err!=nil{return bundleErr("manifest %s is malformed: %v",uuid,err)}
	if m.ManifestFormatVersion!=manifestFormatVersion||m.CDCFormatVersion!=cdcFormatVersion||m.HashAlgorithm!="sha256"{
		return bundleErr("manifest %s declares an unsupported format/CDC/hash version",uuid)
	}
	if m.ManifestUUID!=uuid{return bundleErr("manifest record %s contains manifest %s",uuid,m.ManifestUUID)}
	n:=len(rows)/manifestBinChunk
	if p.occurrences+n>maxBundleChunkOccurrences{return bundleErr("snapshot references more than %d chunk occurrences",maxBundleChunkOccurrences)}
	p.occurrences+=n
	for i:=0;i<len(rows);i+=manifestBinChunk{
		row:=rows[i:i+manifestBinChunk]
		p.feed(bundleChunkDesc{sha:[32]byte(row[:sha256.Size]),length:binary.LittleEndian.Uint32(row[sha256.Size:])})
	}
	return nil
}

'''
Path(sys.argv[2]).write_text(s[:a]+q+s[b:])
