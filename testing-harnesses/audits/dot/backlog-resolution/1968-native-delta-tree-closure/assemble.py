import pathlib,re
d=pathlib.Path(__file__).parent
proof=(d.parent/'1960/variant-lazy/proof.go').read_text()
proof=proof[proof.index('type proofDecoder'):proof.index('type Blob struct')]
for a,b in {'proofDecoder':'deltaDVDecoder','proofScratch':'deltaDVScratch','grow32':'deltaDVGrow32','grow8':'deltaDVGrow8','DVProof':'deltaDVProof'}.items():proof=re.sub(r'\b'+a+r'\b',b,proof)
leaf=(d.parent/'1967/regression_test.go').read_text()
a=leaf.index('var stopDeltaLeaf1967');b=leaf.index('func repeatedList1967',a)
leaf=leaf[a:b];a=leaf.index('type deltaRead1967');b=leaf.index('func deltaPages1967',a);leaf=leaf[:a]+leaf[b:]
leaf=leaf.replace('1967','NativeCP')
# Retain direct codec/level logic from 1967 and scalar pull cursor from1964.
scalar=(d.parent/'1964/regression_test.go').read_text()
a=scalar.index('type deltaLeaf1964');b=scalar.index('func deltaWalk1964',a)
scalar=scalar[a:b].replace('1964','NativeCP')
scalar=scalar.replace('return json.Number(strconv.FormatInt(int64(int32(binary.LittleEndian.Uint32(b))), 10)), true, nil','return int64(int32(binary.LittleEndian.Uint32(b))), true, nil')
scalar=scalar.replace('return json.Number(strconv.FormatInt(int64(binary.LittleEndian.Uint64(b)), 10)), true, nil','return int64(binary.LittleEndian.Uint64(b)), true, nil')
core=(d.parent/'1965/variant-identity/closure.go').read_text()
core=core[core.index('type DV struct'):core.index('func checkpoints(')]
a=core.index('type Checkpoint struct');b=core.index('func safePath',a);core=core[:a]+core[b:]
a=core.index('func streamJSON(');core=core[:a]
names={'DV':'deltaNativeDV','FileAction':'deltaNativeFile','State':'deltaNativeState','safePath':'deltaNativePath','z85':'deltaNativeZ85','z85decode':'deltaNativeZ85Decode','DVProof':'deltaDVProof','action':'deltaNativeAction','parseJSON':'deltaNativeJSON','str':'deltaNativeString','num':'deltaNativeInt','leafAction':'deltaNativeLeaf','deltaBatch':'deltaNativeBatch','newBatch':'newDeltaNativeBatch','classic':'deltaNativeClassic','multi':'deltaNativeMulti','uuidcp':'deltaNativeUUID','candidate':'deltaNativeCheckpoint'}
for a,b in names.items():core=re.sub(r'\b'+a+r'\b',b,core)
core=core.replace('proof(root string, records int64)','proof(src deltaNativeSource, records int64)')
a=core.index('f, e := os.Open(filepath.Join(root, path))');b=core.index('info, e := f.Stat()',a)
core=core[:a]+'''f,e:=src.open(path);if e!=nil{return "",e}
    var version [1]byte
    if n,e:=f.ReadAt(version[:],0);n!=1||e!=nil&&e!=io.EOF||version[0]!=1{return "",fmt.Errorf("DV file version")}
    off:=int64(0);if d.Offset!=nil{off=*d.Offset}
'''+core[b:]
core=core.replace('info, e := f.Stat()\n\tif e != nil || off < 1 || off > info.Size() || d.SizeInBytes+8 > info.Size()-off {','if off < 1 || off > f.Info.Size || d.SizeInBytes+8 > f.Info.Size-off {')
a=core.index('func deltaNativeString(');b=core.index('func deltaNativeLeaf(',a)
core=core[:a]+'''func deltaNativeString(m map[string]any,k string)string{x,_:=m[k].(string);return x}
func deltaNativeInt(m map[string]any,k string)int64{x,_:=m[k].(int64);return x}
'''+core[b:]
core=core.replace('deltaNativeLeaf(m map[string]json.RawMessage)','deltaNativeLeaf(m map[string]any)')
core=core.replace('if len(val) > 0 && string(val) != "null" {','if val != nil {')
# Feature presence and exact protocol reader list.
core=re.sub(r'(Reader, Writer\s+int64)',r'\1\n Features []string',core,count=1)
core=re.sub(r'(reader, writer\s+int64)',r'\1\n features []string',core,count=1)
core=core.replace('struct{ MinReaderVersion, MinWriterVersion int64 }','struct{ MinReaderVersion, MinWriterVersion int64;ReaderFeatures []string }')
core=core.replace('a.reader, a.writer = p.MinReaderVersion, p.MinWriterVersion','a.reader, a.writer = p.MinReaderVersion, p.MinWriterVersion\n\t\t\ta.features=p.ReaderFeatures')
core=core.replace('a.sidecar, a.sideSize = deltaNativeString(m, "sidecar.path"), deltaNativeInt(m, "sidecar.sizeInBytes")','a.sidecar, a.sideSize = deltaNativeString(m, "sidecar.path"), deltaNativeInt(m, "sidecar.sizeInBytes")\n\ta.features,_=m["protocol.readerFeatures"].([]string)\n\tif v,ok:=m["checkpointMetadata.version"].(int64);ok{a.checkpoint=&v}')
a=core.index('type deltaNativeBatch struct');b=core.index('func newDeltaNativeBatch',a)
core=core[:a]+re.sub(r'(reader, writer\s+int64)',r'\1\nfeatures []string',core[a:b])+core[b:]
core=core.replace('b.reader, b.writer = a.reader, a.writer','b.reader, b.writer = a.reader, a.writer\n\t\tb.features=a.features')
core=core.replace('s.Reader, s.Writer = b.reader, b.writer','s.Reader, s.Writer = b.reader, b.writer\n\t\ts.Features=b.features')
core=core.replace('u.RawQuery != "" || u.Fragment != ""','u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" || strings.ContainsAny(s,"?#")')
core=core.replace('deltaDVProof(bytes.NewReader(frame),','deltaDVProof(deltaNativeCtxReader{src.ctx,bytes.NewReader(frame)},')
core=core.replace('deltaDVProof(io.NewSectionReader(f, off, d.SizeInBytes+8),','deltaDVProof(deltaNativeCtxReader{src.ctx,io.NewSectionReader(f, off, d.SizeInBytes+8)},')
(d/'generated-core.txt').write_text(proof+'\n'+leaf+'\n'+scalar+'\n'+core)
