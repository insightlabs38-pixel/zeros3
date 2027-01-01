// IcebergV3LocalPlanOptions selects one immutable local FileTree and one
// Iceberg V3 snapshot. The ordinary table writer remains format-version 2.
type IcebergV3LocalPlanOptions struct {
 Gen uint64
 Metadata, RootCommitment, Ref string
 Snapshot int64
 MaxMetadataBytes int64
 MaxEntries, MaxCandidates int
}
type IcebergV3PartitionValue struct {
 ID int `json:"id"`
 Name string `json:"name"`
 Kind string `json:"kind"`
 Value any `json:"value"`
 key string
 exact bool
}
type IcebergV3FilePlan struct {
 URI string `json:"uri"`
 Path string `json:"path"`
 Format string `json:"format"`
 Content int64 `json:"content"`
 Status int64 `json:"status"`
 Spec int64 `json:"spec"`
 Partition []IcebergV3PartitionValue `json:"partition"`
 DataSequence int64 `json:"data_sequence"`
 FileSequence int64 `json:"file_sequence"`
 Rows int64 `json:"rows"`
 Size int64 `json:"size"`
 FirstRowID *int64 `json:"first_row_id"`
 EqualityIDs []int64 `json:"equality_ids,omitempty"`
 ReferencedDataFile string `json:"referenced_data_file,omitempty"`
 Offset int64 `json:"content_offset,omitempty"`
 Length int64 `json:"content_length,omitempty"`
 Deletes []*IcebergV3FilePlan `json:"deletes,omitempty"`
 ConservativePartition bool `json:"conservative_partition,omitempty"`
}
type IcebergV3LocalPlan struct {
 Tree string `json:"tree"`
 Generation uint64 `json:"generation"`
 RootCommitment string `json:"root_commitment"`
 Metadata string `json:"metadata"`
 MetadataSHA256 string `json:"metadata_sha256"`
 TableUUID string `json:"table_uuid"`
 Snapshot int64 `json:"snapshot_id"`
 Sequence int64 `json:"sequence_number"`
 SnapshotSchema *int64 `json:"snapshot_schema_id"`
 CurrentSchema int64 `json:"current_schema_id"`
 FirstRowID *int64 `json:"first_row_id"`
 NextRowID int64 `json:"next_row_id"`
 Data []*IcebergV3FilePlan `json:"data"`
 MetadataBytes int64 `json:"metadata_bytes"`
 Entries int `json:"manifest_entries"`
 CandidateCount int `json:"delete_candidates"`
 ProofScope string `json:"proof_scope"`
}
type iceV3SpecField struct {ID int `json:"field-id"`; Name string `json:"name"`; Transform string `json:"transform"`}
type iceV3Spec struct {ID int64 `json:"spec-id"`; Fields []iceV3SpecField `json:"fields"`}
type iceV3Snapshot struct {ID int64 `json:"snapshot-id"`; Seq int64 `json:"sequence-number"`; List string `json:"manifest-list"`; Schema *int64 `json:"schema-id"`; First *int64 `json:"first-row-id"`}
type iceV3Meta struct {
 Version int `json:"format-version"`; UUID string `json:"table-uuid"`; Location string `json:"location"`; Current *int64 `json:"current-snapshot-id"`; CurrentSchema int64 `json:"current-schema-id"`; Next *int64 `json:"next-row-id"`; LastSeq int64 `json:"last-sequence-number"`; Snapshots []iceV3Snapshot `json:"snapshots"`; Specs []iceV3Spec `json:"partition-specs"`; Schemas []struct{ID int64 `json:"schema-id"`} `json:"schemas"`; Refs map[string]tableRef `json:"refs"`; Keys []json.RawMessage `json:"encryption-keys"`
}
type iceV3LocalView struct { rd *FileTreeReader; location string; opt IcebergV3LocalPlanOptions; bytes int64; entries int }
func iceV3Bad(s string)error{return tableErr("V3 file plan: %s",s)}
func iceV3LocalPath(p string)bool{if p==""||strings.ContainsAny(p,"\\\x00")||strings.HasPrefix(p,"/"){return false};for _,c:=range strings.Split(p,"/"){if c==""||c=="."||c==".."{return false}};return true}
func(v *iceV3LocalView) rel(uri string)(string,error){p,ok:=strings.CutPrefix(uri,v.location+"/");if !ok||!iceV3LocalPath(p){return "",iceV3Bad("file is outside the pinned table location")};return p,nil}
func(v *iceV3LocalView) charge(n int64)error{if n<0||n>v.opt.MaxMetadataBytes-v.bytes{return iceV3Bad("metadata byte budget")};v.bytes+=n;return nil}
func(v *iceV3LocalView) read(p string)([]byte,error){if !iceV3LocalPath(p){return nil,iceV3Bad("relative metadata path")};f,e:=v.rd.Open(p);if e!=nil{return nil,e};if f.Info.Type!=0||f.Info.Size>tableMaxFile{return nil,iceV3Bad("metadata file type or size")};if e=v.charge(f.Info.Size);e!=nil{return nil,e};b:=make([]byte,f.Info.Size);n,e:=f.ReadAt(b,0);if n!=len(b)||e!=nil&&e!=io.EOF{return nil,cmpErr(e,io.ErrUnexpectedEOF)};return b,nil}
func(v *iceV3LocalView) file(uri string,size int64)(string,error){p,e:=v.rel(uri);if e!=nil{return "",e};info,e:=v.rd.Stat(p);if e!=nil{return "",e};if info.Type!=0||info.Size!=size||size<0{return "",iceV3Bad("file type or size does not match manifest")};return p,nil}
func iceV3Partition(q *bergAvroRecord,sp iceV3Spec)([]IcebergV3PartitionValue,error){t,b,_:=q.value(102,"partition");if t==nil{return nil,iceV3Bad("partition missing")};r,e:=t.cut(b);if e!=nil{return nil,e};if len(r.t.fields)!=len(sp.Fields){return nil,iceV3Bad("partition field count")};out:=make([]IcebergV3PartitionValue,0,len(sp.Fields));for _,f:=range sp.Fields{at:=r.field(f.ID,f.Name);if at<0||r.t.fields[at].id!=f.ID{return nil,iceV3Bad("partition field ID absent")};tt,p,_:=r.value(f.ID,f.Name);x:=IcebergV3PartitionValue{ID:f.ID,Name:f.Name,Kind:"null",exact:true,key:"n"};if tt!=nil{switch tt.kind{
 case "int","long":n,k:=binary.Varint(p);if k<=0||k!=len(p)||tt.kind=="int"&&(n<math.MinInt32||n>math.MaxInt32){return nil,iceV3Bad("partition integer")};x.Kind="integer";x.Value=n;x.key="i"+strconv.FormatInt(n,10)
 case "boolean":if len(p)!=1||p[0]>1{return nil,iceV3Bad("partition boolean")};x.Kind="boolean";x.Value=p[0]!=0;x.key="b"+string(p)
 case "string","bytes":n,k:=binary.Varint(p);if n<0||k<=0||n!=int64(len(p)-k){return nil,iceV3Bad("partition bytes")};p=p[k:];if tt.kind=="string"{if !utf8.Valid(p){return nil,iceV3Bad("partition text")};x.Kind="string";x.Value=string(p);x.key="s"+string(p)}else{x.Kind="bytes";x.Value=hex.EncodeToString(p);x.key="x"+string(p);x.exact=false}
 case "fixed":if len(p)!=tt.size{return nil,iceV3Bad("partition fixed")};x.Kind="fixed";x.Value=hex.EncodeToString(p);x.key="f"+string(p);x.exact=false
 case "float":if len(p)!=4{return nil,iceV3Bad("partition float")};u:=binary.LittleEndian.Uint32(p);if math.IsNaN(float64(math.Float32frombits(u))){u=0x7fc00000};x.Kind="float32-bits";x.Value=fmt.Sprintf("%08x",u);x.key="a"+string(binary.LittleEndian.AppendUint32(nil,u))
 case "double":if len(p)!=8{return nil,iceV3Bad("partition double")};u:=binary.LittleEndian.Uint64(p);if math.IsNaN(math.Float64frombits(u)){u=0x7ff8000000000000};x.Kind="float64-bits";x.Value=fmt.Sprintf("%016x",u);x.key="d"+string(binary.LittleEndian.AppendUint64(nil,u))
 default:return nil,iceV3Bad("unsupported partition field type")}}
 out=append(out,x)};return out,nil}
// Returns possible match and proof of exact comparison. Unknown logical byte
// types and differing physical representations conservatively keep candidates.
func iceV3PartMatch(a,b []IcebergV3PartitionValue)(bool,bool){if len(a)!=len(b){return false,false};exact:=true;for i,x:=range a{y:=b[i];if x.ID!=y.ID{return false,false};if x.key==y.key{continue};if x.Kind=="null"||y.Kind=="null"{return false,true};if x.Kind==y.Kind&&x.exact&&y.exact{return false,true};exact=false};return true,exact}
func iceV3Unpartitioned(sp iceV3Spec)bool{return !slices.ContainsFunc(sp.Fields,func(f iceV3SpecField)bool{return f.Transform!="void"})}
func iceV3PartKey(sp int64,p []IcebergV3PartitionValue)(string,bool){b:=binary.AppendVarint(nil,sp);for _,x:=range p{if !x.exact{return "",false};b=binary.AppendVarint(b,int64(x.ID));b=binary.AppendUvarint(b,uint64(len(x.key)));b=append(b,x.key...)};return string(b),true}
func(v *iceV3LocalView) vectorFooter(d *IcebergV3FilePlan)error{
 f,e:=v.rd.Open(d.Path);if e!=nil{return e};if d.Size<16||d.Offset<4||d.Length<=0||d.Offset>d.Size-d.Length{return iceV3Bad("deletion vector range")};var head [4]byte;var tail [12]byte
 read:=func(b []byte,off int64)error{if e:=v.charge(int64(len(b)));e!=nil{return e};n,e:=f.ReadAt(b,off);if n!=len(b)||e!=nil&&e!=io.EOF{return cmpErr(e,io.ErrUnexpectedEOF)};return nil};if e=read(head[:],0);e!=nil{return e};if e=read(tail[:],d.Size-12);e!=nil{return e};if string(head[:])!="PFA1"||string(tail[8:])!="PFA1"||binary.LittleEndian.Uint32(tail[4:8])!=0{return iceV3Bad("unsupported Puffin footer or flags")};n:=int64(binary.LittleEndian.Uint32(tail[:4]));at:=d.Size-12-n;if n<=0||n>tableMaxFile||at<8||d.Offset+d.Length>at-4{return iceV3Bad("Puffin footer bounds")};if n+4>v.opt.MaxMetadataBytes-v.bytes{return iceV3Bad("Puffin footer budget")};raw:=make([]byte,n+4);if e=read(raw,at-4);e!=nil{return e};if string(raw[:4])!="PFA1"{return iceV3Bad("Puffin footer start")}
 var foot struct{Blobs []struct{Type string `json:"type"`;Offset int64 `json:"offset"`;Length int64 `json:"length"`;Compression string `json:"compression-codec"`;Properties map[string]string `json:"properties"`} `json:"blobs"`};if e=json.Unmarshal(raw[4:],&foot);e!=nil{return e};matches:=0; ranges:=make([][2]int64,0,len(foot.Blobs));for _,b:=range foot.Blobs{if b.Offset<4||b.Length<=0||b.Offset>at-4-b.Length{return iceV3Bad("Puffin blob bounds")};ranges=append(ranges,[2]int64{b.Offset,b.Offset+b.Length});if b.Offset==d.Offset&&b.Length==d.Length{matches++;n,e:=strconv.ParseInt(b.Properties["cardinality"],10,64);if e!=nil||n!=d.Rows||b.Type!="deletion-vector-v1"||b.Compression!=""||b.Properties["referenced-data-file"]!=d.ReferencedDataFile{return iceV3Bad("Puffin vector descriptor")}}};if matches!=1{return iceV3Bad("Puffin vector descriptor absent or duplicate")};slices.SortFunc(ranges,func(a,b [2]int64)int{return cmp.Compare(a[0],b[0])});for i:=1;i<len(ranges);i++{if ranges[i][0]<ranges[i-1][1]{return iceV3Bad("overlapping Puffin ranges")}};return nil
}
// TableV3LocalPlan reads only manifest/metadata and the selected file sizes
// from a pinned local FileTree. FirstRowID is an inherited starting value,
// never a claim about physically stored reserved row-lineage columns.
func(s *Store) TableV3LocalPlan(id string,opt IcebergV3LocalPlanOptions)(*IcebergV3LocalPlan,error){
 if !iceV3LocalPath(opt.Metadata)||opt.Snapshot<0||opt.Ref!=""&&opt.Snapshot!=0{return nil,iceV3Bad("metadata or snapshot selection")};if opt.MaxMetadataBytes==0{opt.MaxMetadataBytes=bergObjectMax};if opt.MaxEntries==0{opt.MaxEntries=1<<20};if opt.MaxCandidates==0{opt.MaxCandidates=1<<22};if opt.MaxMetadataBytes<1||opt.MaxEntries<1||opt.MaxCandidates<1{return nil,iceV3Bad("resource budget")}
 rd,e:=s.FileTreeOpenReader(id,opt.Gen);if e!=nil{return nil,e};defer rd.Close();root:=hex.EncodeToString(rd.root.commit[:]);if opt.RootCommitment!=""&&opt.RootCommitment!=root{return nil,iceV3Bad("tree commitment mismatch")};defer s.beginRead()();v:=&iceV3LocalView{rd:rd,opt:opt};raw,e:=v.read(opt.Metadata);if e!=nil{return nil,e};digest:=sha256.Sum256(raw);metaBytes:=raw;if len(raw)>=2&&raw[0]==0x1f&&raw[1]==0x8b{z,e:=gzip.NewReader(bytes.NewReader(raw));if e!=nil{return nil,e};metaBytes,e=readAllLimited(z,min(int64(tableMaxFile),opt.MaxMetadataBytes-v.bytes));ce:=z.Close();if e!=nil||ce!=nil{return nil,errors.Join(e,ce)};if e=v.charge(int64(len(metaBytes)));e!=nil{return nil,e}};var m iceV3Meta;if e=json.Unmarshal(metaBytes,&m);e!=nil{return nil,e};if m.Version!=3||m.Next==nil||*m.Next<0||m.LastSeq<0||len(m.Keys)!=0{return nil,iceV3Bad("metadata version, row-id or encryption")};if _,ok:=nsParseUUID(m.UUID);!ok{return nil,iceV3Bad("table UUID")};v.location=strings.TrimRight(m.Location,"/");if v.location==""{return nil,iceV3Bad("table location")};schemas:=map[int64]bool{};for _,x:=range m.Schemas{if x.ID<0||schemas[x.ID]{return nil,iceV3Bad("schema identity")};schemas[x.ID]=true};if !schemas[m.CurrentSchema]{return nil,iceV3Bad("current schema")}
 sid:=opt.Snapshot;if opt.Ref!=""{r,ok:=m.Refs[opt.Ref];if !ok||r.Type!="branch"&&r.Type!="tag"{return nil,iceV3Bad("unknown ref")};sid=r.ID};if sid==0&&opt.Ref==""&&m.Current!=nil{sid=*m.Current};empty:=opt.Snapshot==0&&opt.Ref==""&&(m.Current==nil||*m.Current==-1||*m.Current==0);if sid<=0&&!empty{return nil,iceV3Bad("no selected snapshot")};snaps:=map[int64]bool{};var snap *iceV3Snapshot;for i:=range m.Snapshots{x:=&m.Snapshots[i];if x.ID<=0||snaps[x.ID]||x.Seq<0||x.Seq>m.LastSeq{return nil,iceV3Bad("snapshot identity or sequence")};snaps[x.ID]=true;if x.ID==sid{snap=x}};if !empty&&(snap==nil||snap.Schema!=nil&&!schemas[*snap.Schema]){return nil,iceV3Bad("snapshot or schema not retained")};if snap!=nil&&snap.First!=nil&&(*snap.First<0||*snap.First>*m.Next){return nil,iceV3Bad("snapshot row-id bound")};specs:=map[int64]iceV3Spec{};for _,sp:=range m.Specs{if sp.ID<0{return nil,iceV3Bad("partition spec")};if _,ok:=specs[sp.ID];ok{return nil,iceV3Bad("duplicate spec")};ids:=map[int]bool{};for _,f:=range sp.Fields{if f.ID<=0||f.Name==""||f.Transform==""||ids[f.ID]{return nil,iceV3Bad("partition field identity")};ids[f.ID]=true};specs[sp.ID]=sp}
 if empty{return &IcebergV3LocalPlan{Tree:rd.root.Tree,Generation:rd.root.Gen,RootCommitment:root,Metadata:opt.Metadata,MetadataSHA256:hex.EncodeToString(digest[:]),TableUUID:m.UUID,CurrentSchema:m.CurrentSchema,NextRowID:*m.Next,Data:[]*IcebergV3FilePlan{},MetadataBytes:v.bytes,ProofScope:"pinned metadata; no selected current snapshot"},nil}
 p:=&IcebergV3LocalPlan{Tree:rd.root.Tree,Generation:rd.root.Gen,RootCommitment:root,Metadata:opt.Metadata,MetadataSHA256:hex.EncodeToString(digest[:]),TableUUID:m.UUID,Snapshot:snap.ID,Sequence:snap.Seq,SnapshotSchema:snap.Schema,CurrentSchema:m.CurrentSchema,FirstRowID:snap.First,NextRowID:*m.Next,Data:[]*IcebergV3FilePlan{},ProofScope:"pinned metadata and file lengths; inherited file row IDs only, not physical row lineage or decoded values"}
 listPath,e:=v.rel(snap.List);if e!=nil{return nil,e};list,e:=v.read(listPath);if e!=nil{return nil,e};data:=map[string]*IcebergV3FilePlan{};var deletes []*IcebergV3FilePlan;seenMan:=map[string]bool{};seenDel:=map[string]bool{}
 e=bergList(list,nil,func(mm *bergManifest,r *bergAvroRecord)error{
  if seenMan[mm.path]{return iceV3Bad("duplicate manifest")};seenMan[mm.path]=true;seq,ok:=r.long(515,"sequence_number");content,has:=r.long(517,"content");sp,exists:=specs[mm.spec];if !ok||!has||!exists||seq<0||seq>snap.Seq||content<0||content>1||mm.deletes!=(content==1){return iceV3Bad("manifest sequence, spec or content")};first,has:=r.long(520,"first_row_id");var assigned *int64;if has{if first<0||first>*m.Next||mm.deletes{return iceV3Bad("manifest first row ID")};assigned=&first};mp,e:=v.file(mm.path,mm.size);if e!=nil{return e};mf,e:=v.read(mp);if e!=nil{return e};a,e:=bergAvroOpen(mf);if e!=nil{return e}
  return a.each(nil,func(r *bergAvroRecord)error{
   if v.entries>=opt.MaxEntries{return iceV3Bad("manifest entry budget")};v.entries++;st,ok:=r.long(0,"status");if !ok||st<0||st>2{return iceV3Bad("manifest entry status")};ds,hd:=r.long(3,"sequence_number");fs,hf:=r.long(4,"file_sequence_number");if st!=1&&(!hd||!hf){return iceV3Bad("existing/deleted entry sequence missing")};if !hd{ds=seq};if !hf{fs=seq};if ds<0||ds>fs||fs>snap.Seq{return iceV3Bad("entry sequence")};if st==2{return nil};tt,rb,_:=r.value(2,"data_file");if tt==nil{return iceV3Bad("manifest file entry")};q,e:=tt.cut(rb);if e!=nil{return e};uri,a:=q.text(100,"file_path");format,b:=q.text(101,"file_format");rows,c:=q.long(103,"record_count");size,d:=q.long(104,"file_size_in_bytes");kind,k:=q.long(134,"content");if !a||!b||!c||!d||!k||rows<0||size<0||kind<0||kind>2||(kind==0)!=(content==0){return iceV3Bad("file fields or content")};if _,key,_:=q.value(131,"key_metadata");key!=nil{return iceV3Bad("encrypted data or delete file")};rel,e:=v.file(uri,size);if e!=nil{return e};part,e:=iceV3Partition(&q,sp);if e!=nil{return e};f:=&IcebergV3FilePlan{URI:uri,Path:rel,Format:format,Content:kind,Status:st,Spec:mm.spec,Partition:part,DataSequence:ds,FileSequence:fs,Rows:rows,Size:size}
   switch kind{case 0:if format!="PARQUET"&&format!="ORC"&&format!="AVRO"{return iceV3Bad("data format")};if _,ok:=data[uri];ok{return iceV3Bad("duplicate data file")};first,has:=q.long(142,"first_row_id");if has{f.FirstRowID=&first}else if assigned!=nil{tmp:=*assigned;f.FirstRowID=&tmp;if rows>*m.Next-*assigned{return iceV3Bad("inherited row-id range")};*assigned+=rows};if f.FirstRowID!=nil&&(*f.FirstRowID<0||*f.FirstRowID>*m.Next||rows>*m.Next-*f.FirstRowID){return iceV3Bad("file row-id range")};if snap.First!=nil&&f.FirstRowID==nil{return iceV3Bad("V3 snapshot has unassigned data row IDs")};data[uri]=f
   case 1:f.ReferencedDataFile,_=q.text(143,"referenced_data_file");if format=="PUFFIN"{off,a:=q.long(144,"content_offset");n,b:=q.long(145,"content_size_in_bytes");if !a||!b||f.ReferencedDataFile==""{return iceV3Bad("vector range or target")};f.Offset,f.Length=off,n;if e:=v.vectorFooter(f);e!=nil{return e}}else if format!="PARQUET"&&format!="ORC"&&format!="AVRO"{return iceV3Bad("position delete format")};deletes=append(deletes,f)
   case 2:if format!="PARQUET"&&format!="ORC"&&format!="AVRO"{return iceV3Bad("equality format")};t,b,_:=q.value(135,"equality_ids");if t==nil||t.kind!="array"{return iceV3Bad("equality field IDs")};ids:=map[int64]bool{};valid:=true;n,ok:=t.items(b,0,func(p []byte){i,n:=binary.Varint(p);if n!=len(p)||i<=0||ids[i]{valid=false};ids[i]=true;f.EqualityIDs=append(f.EqualityIDs,i)});if !ok||n!=len(b)||!valid||len(ids)==0{return iceV3Bad("equality field IDs")};deletes=append(deletes,f)
   };if kind!=0{key:=f.URI+"\x00"+strconv.FormatInt(f.Offset,10)+"/"+strconv.FormatInt(f.Length,10);if seenDel[key]{return iceV3Bad("duplicate delete file or slice")};seenDel[key]=true};return nil
  })
 });if e!=nil{return nil,e}
 // Route exact scalar partitions by canonical spec/value key. Unknown logical
 // byte encodings are conservatively compared only within the same spec.
 global:=[]*IcebergV3FilePlan{};byKey:=map[string][]*IcebergV3FilePlan{};bySpec:=map[int64][]*IcebergV3FilePlan{};unknown:=map[int64][]*IcebergV3FilePlan{};vectors:=map[string]*IcebergV3FilePlan{}
 for _,x:=range deletes{if x.Content==1&&x.Format=="PUFFIN"{d:=data[x.ReferencedDataFile];if d==nil||d.Spec!=x.Spec||d.DataSequence>x.DataSequence||x.Rows>d.Rows||vectors[x.ReferencedDataFile]!=nil{return nil,iceV3Bad("vector target, sequence, cardinality or uniqueness")};same,exact:=iceV3PartMatch(d.Partition,x.Partition);if !same||!exact{return nil,iceV3Bad("vector partition binding")};vectors[x.ReferencedDataFile]=x;continue};if x.Content==2&&iceV3Unpartitioned(specs[x.Spec]){global=append(global,x);continue};bySpec[x.Spec]=append(bySpec[x.Spec],x);if k,ok:=iceV3PartKey(x.Spec,x.Partition);ok{byKey[k]=append(byKey[k],x)}else{unknown[x.Spec]=append(unknown[x.Spec],x)}}
 // A spec with multiple observed non-null physical kinds cannot use only a
 // single canonical partition key: type promotion/unknown logical encodings
 // require conservative comparison rather than dropping a possible delete.
 kinds:=map[int64]map[int]string{};mixed:=map[int64]bool{}
 note:=func(f *IcebergV3FilePlan){if kinds[f.Spec]==nil{kinds[f.Spec]=map[int]string{}};for _,p:=range f.Partition{if p.Kind=="null"{continue};if k,ok:=kinds[f.Spec][p.ID];ok&&k!=p.Kind{mixed[f.Spec]=true}else{kinds[f.Spec][p.ID]=p.Kind}}};for _,f:=range data{note(f)};for _,f:=range deletes{note(f)}
 cmpFile:=func(a,b *IcebergV3FilePlan)int{return cmp.Or(strings.Compare(a.URI,b.URI),cmp.Compare(a.Offset,b.Offset))};for _,d:=range data{p.Data=append(p.Data,d)};slices.SortFunc(p.Data,cmpFile)
 for _,d:=range p.Data{add:=func(x *IcebergV3FilePlan)error{if p.CandidateCount>=opt.MaxCandidates{return iceV3Bad("delete candidate budget")};d.Deletes=append(d.Deletes,x);p.CandidateCount++;return nil};vector:=vectors[d.URI];if vector!=nil{if e:=add(vector);e!=nil{return nil,e}};for _,x:=range global{if x.DataSequence>d.DataSequence{if e:=add(x);e!=nil{return nil,e}}};var scoped [][]*IcebergV3FilePlan;if k,ok:=iceV3PartKey(d.Spec,d.Partition);ok&&!mixed[d.Spec]{scoped=[][]*IcebergV3FilePlan{byKey[k],unknown[d.Spec]}}else{scoped=[][]*IcebergV3FilePlan{bySpec[d.Spec]}};for _,l:=range scoped{for _,x:=range l{if x.Content==1&&(vector!=nil||x.DataSequence<d.DataSequence||x.ReferencedDataFile!=""&&x.ReferencedDataFile!=d.URI)||x.Content==2&&x.DataSequence<=d.DataSequence{continue};match,exact:=iceV3PartMatch(d.Partition,x.Partition);if !match{continue};if !exact{d.ConservativePartition=true};if e:=add(x);e!=nil{return nil,e}}};slices.SortFunc(d.Deletes,cmpFile)};p.MetadataBytes=v.bytes;p.Entries=v.entries;return p,nil
}
func runTableV3LocalPlan(args []string){f:=flag.NewFlagSet("table v3-plan",flag.ExitOnError);dir:=f.String("store","./zeros3-data","offline store");var o IcebergV3LocalPlanOptions;f.Uint64Var(&o.Gen,"gen",0,"selected tree generation");f.StringVar(&o.Metadata,"metadata","","relative metadata file in tree");f.StringVar(&o.RootCommitment,"root-sha","","expected tree commitment");f.StringVar(&o.Ref,"ref","","snapshot ref");f.Int64Var(&o.Snapshot,"snapshot",0,"snapshot ID");f.Int64Var(&o.MaxMetadataBytes,"max-metadata-bytes",0,"total metadata read budget (0: default)");f.IntVar(&o.MaxEntries,"max-entries",0,"manifest entry budget (0: default)");f.IntVar(&o.MaxCandidates,"max-candidates",0,"delete candidate budget (0: default)");f.Parse(args);if f.NArg()!=1||o.Metadata==""{tableFail(iceV3Bad("tree and metadata file required"))};tableFail(func()error{if _,e:=os.Stat(filepath.Join(*dir,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*dir,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*dir);if e!=nil{return e};defer s.Close();p,e:=s.TableV3LocalPlan(f.Arg(0),o);if e!=nil{return e};volPrint(p);return nil}())}
