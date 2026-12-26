import pathlib,json,hashlib,struct,copy
import pyarrow.parquet as pq
from fastavro import writer,reader
import lz4.frame
d=pathlib.Path(__file__).parent
src=pathlib.Path("/tmp/zs-resume/studies/1959/data")
old=pathlib.Path("/tmp/zs-resume/studies/1936/data")
rows=[r for r in json.loads((src/"manifest.json").read_text()) if r["ParquetBytes"] and r["Count"]]
assert len(rows)==3
base="s3://table/"
schema={"type":"struct","schema-id":0,"fields":[{"id":1,"name":"line","required":True,"type":"binary"},{"id":2,"name":"size","required":True,"type":"int"}]}
def fld(name,typ,i,opt=False):
 x={"name":name,"type":(["null",typ] if opt else typ),"field-id":i}
 if opt:x["default"]=None
 return x
file_fields=[fld("content","int",134),fld("file_path","string",100),fld("file_format","string",101),fld("partition",{"type":"record","name":"r102","fields":[]},102),fld("record_count","long",103),fld("file_size_in_bytes","long",104)]
for name,i,key,val,typ in [("column_sizes",108,117,118,"long"),("value_counts",109,119,120,"long"),("null_value_counts",110,121,122,"long"),("nan_value_counts",137,138,139,"long"),("lower_bounds",125,126,127,"bytes"),("upper_bounds",128,129,130,"bytes")]:
 file_fields.append(fld(name,{"type":"array","items":{"type":"record","name":f"k{key}_v{val}","fields":[fld("key","int",key),fld("value",typ,val)]},"logicalType":"map"},i,True))
file_fields.extend([fld("key_metadata","bytes",131,True),fld("split_offsets",{"type":"array","items":"long","element-id":133},132,True),fld("equality_ids",{"type":"array","items":"int","element-id":136},135,True),fld("sort_order_id","int",140,True),fld("first_row_id","long",142,True),fld("referenced_data_file","string",143,True),fld("content_offset","long",144,True),fld("content_size_in_bytes","long",145,True)])
manifest_schema={"type":"record","name":"manifest_entry","fields":[fld("status","int",0),fld("snapshot_id","long",1,True),fld("sequence_number","long",3,True),fld("file_sequence_number","long",4,True),fld("data_file",{"type":"record","name":"r2","fields":file_fields},2)]}
summary_type={"type":"record","name":"r508","fields":[fld("contains_null","boolean",509),fld("contains_nan","boolean",518,True),fld("lower_bound","bytes",510,True),fld("upper_bound","bytes",511,True)]}
list_schema={"type":"record","name":"manifest_file","fields":[fld("manifest_path","string",500),fld("manifest_length","long",501),fld("partition_spec_id","int",502),fld("content","int",517),fld("sequence_number","long",515),fld("min_sequence_number","long",516),fld("added_snapshot_id","long",503),fld("added_files_count","int",504),fld("existing_files_count","int",505),fld("deleted_files_count","int",506),fld("added_rows_count","long",512),fld("existing_rows_count","long",513),fld("deleted_rows_count","long",514),fld("partitions",{"type":"array","items":summary_type,"element-id":508},507,True),fld("key_metadata","bytes",519,True),fld("first_row_id","long",520,True)]}
def rec(content,path,fmt,rows,size,**kw):
 return {"status":1,"snapshot_id":1+content,"sequence_number":1+content,"file_sequence_number":1+content,"data_file":{"content":content,"file_path":path,"file_format":fmt,"partition":{},"record_count":rows,"file_size_in_bytes":size,**kw}}
def write_avro(p,sch,items,meta):
 with p.open("wb") as f:writer(f,sch,items,codec="null",metadata=meta,sync_marker=hashlib.sha256(p.name.encode()).digest()[:16])
 with p.open("rb") as f:
  actual=list(reader(f));assert len(actual)==len(items)
  if items and "data_file" in items[0]:
   for a,b in zip(actual,items):
    assert a["data_file"]["file_path"]==b["data_file"]["file_path"] and a["data_file"]["record_count"]==b["data_file"]["record_count"]
blob=(src/"actual-multi.native.puffin").read_bytes()
fn=struct.unpack_from("<I",blob,len(blob)-12)[0];ft=len(blob)-12-fn;assert blob[ft-4:ft]==b"PFA1"
footer=json.loads(blob[ft:ft+fn])
data_records=[];inputs=[];total=0
for r in rows:
 p=old/(r["Name"]+"-old.parquet");b=p.read_bytes();n=pq.ParquetFile(p).metadata.num_rows
 assert r["Path"]==base+"data/"+hashlib.sha256(b).hexdigest()+".parquet"
 data_records.append(rec(0,r["Path"],"PARQUET",n,len(b),first_row_id=total));total+=n
 inputs.append(dict(path=r["Path"].removeprefix(base),file=str(p),sha256=hashlib.sha256(b).hexdigest(),bytes=len(b)))
fixturecases=[]
for case in ("plain","compressed","wrong-count","wrong-offset","duplicate-live"):
 root=d/"data"/case;root.mkdir(parents=True,exist_ok=True)
 puff=blob
 if case=="compressed":
  comp=lz4.frame.compress(blob[ft:ft+fn],store_size=True,block_checksum=True,content_checksum=True)
  puff=blob[:ft]+comp+struct.pack("<I",len(comp))+b"\1\0\0\0PFA1"
 (root/"vectors.puffin").write_bytes(puff)
 deletes=[]
 for v,r in zip(footer["blobs"],rows):
  assert v["properties"]["referenced-data-file"]==r["Path"]
  deletes.append(rec(1,base+"data/vectors.puffin","PUFFIN",r["Count"],len(puff),referenced_data_file=r["Path"],content_offset=v["offset"],content_size_in_bytes=v["length"]))
 if case=="wrong-count":deletes[0]["data_file"]["record_count"]+=1
 if case=="wrong-offset":deletes[0]["data_file"]["content_offset"]+=1
 if case=="duplicate-live":deletes.append(copy.deepcopy(deletes[0]))
 manifest_meta={"schema":json.dumps(schema),"partition-spec":"[]","partition-spec-id":"0","format-version":"3"}
 dm=root/"data.avro";vm=root/"deletes.avro"
 write_avro(dm,manifest_schema,data_records,{**manifest_meta,"content":"data"})
 write_avro(vm,manifest_schema,deletes,{**manifest_meta,"content":"deletes"})
 def entry(p,c,n,nrows,snapshot):
  return {"manifest_path":base+"metadata/"+p.name,"manifest_length":p.stat().st_size,"partition_spec_id":0,"content":c,"sequence_number":snapshot,"min_sequence_number":snapshot,"added_snapshot_id":snapshot,"added_files_count":n,"existing_files_count":0,"deleted_files_count":0,"added_rows_count":nrows,"existing_rows_count":0,"deleted_rows_count":0,"partitions":[],"key_metadata":None,"first_row_id":0 if c==0 else None}
 a=entry(dm,0,len(data_records),total,1);z=entry(vm,1,len(deletes),sum(v["data_file"]["record_count"] for v in deletes),2)
 write_avro(root/"snap1.avro",list_schema,[a],{"snapshot-id":"1","parent-snapshot-id":"null","sequence-number":"1","format-version":"3"})
 write_avro(root/"snap2.avro",list_schema,[a,z],{"snapshot-id":"2","parent-snapshot-id":"1","sequence-number":"2","format-version":"3"})
 summary={"total-data-files":str(len(data_records)),"total-records":str(total)}
 metadata={"format-version":3,"table-uuid":"8bf049be-9035-42c3-bd41-ddb06bfd1961","location":"s3://table","last-sequence-number":2,"last-updated-ms":1798250001000,"last-column-id":2,"schemas":[schema],"current-schema-id":0,"partition-specs":[{"spec-id":0,"fields":[]}],"default-spec-id":0,"last-partition-id":999,"sort-orders":[{"order-id":0,"fields":[]}],"default-sort-order-id":0,"properties":{"schema.name-mapping.default":json.dumps([{"field-id":1,"names":["line"]},{"field-id":2,"names":["size"]}])},"current-snapshot-id":2,"next-row-id":total,"refs":{"main":{"snapshot-id":2,"type":"branch"}},"snapshots":[{"snapshot-id":1,"sequence-number":1,"timestamp-ms":1798250000000,"manifest-list":base+"metadata/snap1.avro","schema-id":0,"first-row-id":0,"added-rows":total,"summary":{"operation":"append",**summary}},{"snapshot-id":2,"parent-snapshot-id":1,"sequence-number":2,"timestamp-ms":1798250001000,"manifest-list":base+"metadata/snap2.avro","schema-id":0,"first-row-id":total,"added-rows":0,"summary":{"operation":"delete",**summary}}],"snapshot-log":[{"timestamp-ms":1798250000000,"snapshot-id":1},{"timestamp-ms":1798250001000,"snapshot-id":2}],"metadata-log":[]}
 (root/"v2.metadata.json").write_text(json.dumps(metadata,separators=(",",":")))
 objs=[]
 for p in sorted(root.iterdir()):
  b=p.read_bytes();key="data/"+p.name if p.name=="vectors.puffin" else "metadata/"+p.name
  objs.append(dict(path=key,file=str(p),bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
 fixturecases.append(dict(name=case,objects=inputs+objs))
(d/"data/manifest.json").write_text(json.dumps(fixturecases,indent=2)+"\n")
print("actual producer data and independently generated standard v3 manifests",len(fixturecases),total)
