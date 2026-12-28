from pathlib import Path
import sys,difflib
p=Path('studies/3240');s=Path(sys.argv[1]).read_text();new=s
def rep(a,b):
 global new
 assert new.count(a)==1,(a,new.count(a));new=new.replace(a,b)
rep('type ipcFrameNative struct {\n','type ipcFrameNative struct {\n version uint16\n')
rep('type ipcPlanNative struct {\n','type ipcPlanNative struct {\n schemaVersion,maxVersion uint16\n schemaModern bool\n')
rep('kind, e := fb.scalar8(root, 1)\n\tif e != nil || kind < 1 || kind > 3 {','var version uint16\n vf,ok,e:=fb.field(root,0,2);if e!=nil{return fail(e)};if ok{version=binary.LittleEndian.Uint16(fb.b[vf:])}\n kind, e := fb.scalar8(root, 1)\n\tif e != nil || kind < 1 || kind > 3 {')
rep('end: p + body, kind: kind, header: h, fb: fb, wire: append(prefix, b...)','end: p + body, kind: kind, version:version, header: h, fb: fb, wire: append(prefix, b...)')
rep('out.schemaEnd = f.end\n\tout.schema = f.wire','out.schemaEnd = f.end\n out.schemaVersion=f.version;out.maxVersion=f.version;out.schemaModern=binary.LittleEndian.Uint32(f.wire)==0xffffffff\n\tout.schema = f.wire')
rep('out.messages++\n\t\tswitch g.kind {','out.messages++\n out.maxVersion=max(out.maxVersion,g.version)\n\t\tswitch g.kind {')
rep('type ArrowIPCStreamComposeReceipt struct {\n','type ArrowIPCStreamComposeReceipt struct {\n SchemaSource int // zero-based input providing output schema wire\n RequiredMetadataVersion uint16 // Arrow MetadataVersion enum, max declared source message\n EquivalentSchemaWire bool // semantic equivalence used for differing source schema wire\n')
rep('// checked independent IPC streams with exactly identical schema wire.','// checked independent IPC streams with identical schema wire or exact known\n// semantic schema equivalence. Differing V4/V5 wire uses the newest original\n// schema (modern envelope on a tie), preserving all original data messages.')
rep('var schema []byte\n\tvar sourceBytes int64','var schema,semantic []byte\n var schemaVersion uint16;var schemaModern bool\n\tvar sourceBytes int64')
a=new.index('\t\tif i == 0 {\n\t\t\tschema = bytes.Clone(p.schema)',new.index('func (s *Store) FileTreeComposeArrowIPCStreams'))
b=new.index('\n\t\tsources = append(sources, ComposeSource',a)
new=new[:a]+'''        out.RequiredMetadataVersion=max(out.RequiredMetadataVersion,p.maxVersion)
        if i==0{schema=bytes.Clone(p.schema);schemaVersion=p.schemaVersion;schemaModern=p.schemaModern;out.SchemaSource=i
        }else if !bytes.Equal(schema,p.schema){
          if schemaVersion<3||schemaVersion>4||p.schemaVersion<3||p.schemaVersion>4{return fail(fmt.Errorf("IPC differing schema metadata version not qualified"))}
          if semantic==nil{semantic,e=ipcSemanticSchemaWire(schema,l.MaxSchemaFields,l.MaxMetadataBytes);if e!=nil{return fail(e)}}
          q,e:=ipcSemanticSchemaWire(p.schema,l.MaxSchemaFields,l.MaxMetadataBytes);if e!=nil{return fail(e)};if !bytes.Equal(semantic,q){return fail(fmt.Errorf("IPC semantic schema mismatch"))}
          out.EquivalentSchemaWire=true
          if p.schemaVersion>schemaVersion||p.schemaVersion==schemaVersion&&p.schemaModern&&!schemaModern{schema=bytes.Clone(p.schema);schemaVersion=p.schemaVersion;schemaModern=p.schemaModern;out.SchemaSource=i}
        }''' +new[b:]
a=new.index('\n\tif l.MaxResultBytes-out.Bytes < 8 {',new.index('func (s *Store) FileTreeComposeArrowIPCStreams'))
new=new[:a]+'''
 if out.EquivalentSchemaWire&&(out.RequiredMetadataVersion>schemaVersion||out.RequiredMetadataVersion>4){return fail(fmt.Errorf("IPC no schema advertises required message version"))}
 n:=int64(len(schema));if n>l.MaxResultBytes-out.Bytes{return fail(fmt.Errorf("IPC schema/result budget"))};out.Bytes+=n;out.SchemaSHA=sha256.Sum256(schema);i:=out.SchemaSource;ranges=append([]ComposeRange{{Source:&i,Length:&n}},ranges...)
'''+new[a:]
new+='\n'+'''func ipcSemanticSchemaWire(raw []byte,maxFields int,maxBytes int64)([]byte,error){
 left:=int64(len(raw));f,e:=ipcFrameAtNative(bytes.NewReader(raw),int64(len(raw)),0,&left);if e!=nil{return nil,e};if f.kind!=1||f.end!=int64(len(raw)){return nil,fmt.Errorf("IPC schema wire envelope")}
 return canonicalSchema(f.fb,f.header,maxFields,int(min(maxBytes,int64(math.MaxInt))))
}
'''
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
