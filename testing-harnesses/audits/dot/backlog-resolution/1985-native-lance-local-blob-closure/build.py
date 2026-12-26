from pathlib import Path
import subprocess,difflib,re
d=Path(__file__).parent;s=Path('/tmp/zs-resume/studies/1979/final/zeros3.go').read_text()
anchor='func lanceNativePlan(src lanceNativeSource, version uint64, deep bool)'
assert s.count(anchor)==1
o=s.replace(anchor,(d/'blob-core.txt').read_text()+'\n'+anchor,1)
a=o.index('// Managed blob extension metadata');b=o.index('\n\tpaths :=',a)
o=o[:a]+'''// Only a released top-level Blob v2 field with a locally decoded descriptor is supported.
 blobFields:=map[uint64]bool{}
 if e=m.each(1,func(f lanceWireNative)error{
  logical,e:=f.str(5);if e!=nil{return e};if strings.Contains(strings.ToLower(logical),"blob"){return fmt.Errorf("Lance unsupported logical Blob form")}
  id,e:=f.u(3);if e!=nil{return e};parent,e:=f.u(4);if e!=nil{return e}
  ext:="";var other []string
  if e=f.each(10,func(k lanceWireNative)error{name,e:=k.str(1);if e!=nil{return e};value,e:=k.str(2);if e!=nil{return e};switch name{case "ARROW:extension:name":ext=value;case "ARROW:extension:metadata":if value!=""{return fmt.Errorf("Lance nonempty extension metadata not covered")};default:if strings.Contains(strings.ToLower(name),"blob"){other=append(other,name)}};return nil});e!=nil{return e}
  if ext==""&&len(other)==0{return nil}
  if ext!="lance.blob.v2"||logical!="struct"||int32(parent)!=-1||id>math.MaxInt32{return fmt.Errorf("Lance unsupported nested or legacy Blob extension")}
  for _,name:=range other{switch name{case "lance-encoding:blob-dedicated-size-threshold","lance-encoding:blob-pack-file-size-threshold","lance-encoding:blob-inline-size-threshold":default:return fmt.Errorf("Lance unsupported Blob field metadata %s",name)}}
  if blobFields[id]{return fmt.Errorf("Lance duplicate Blob field ID")};blobFields[id]=true;return nil
 });e!=nil{return res,e}
 '''+o[b:]
a='\t\tif len(a[2]) == 0 {'
assert o.count(a)==1;o=o.replace(a,'\t\tblobSeen:=map[uint64]bool{}\n'+a,1)
a='\t\t\tres.DataFiles++\n\t\t\treturn nil'
assert o.count(a)==1
o=o.replace(a,'''res.DataFiles++
 if len(blobFields)>0{
  fields,e:=lanceNativePacked(f,2);if e!=nil{return e};columns,e:=lanceNativePacked(f,3);if e!=nil||len(fields)!=len(columns){return fmt.Errorf("Lance blob field mapping")}
  for i,id:=range fields{if !blobFields[id]{continue};if blobSeen[id]||columns[i]>math.MaxInt32{return fmt.Errorf("Lance duplicate/invalid Blob column")};blobSeen[id]=true
   proof,e:=lanceNativeBlobDescriptors(src,q,columns[i],nr,add);if e!=nil{return e};if proof.descriptors>math.MaxUint64-res.BlobDescriptors||proof.payload>math.MaxUint64-res.BlobPayloadBytes{return fmt.Errorf("Lance blob count overflow")};res.BlobDescriptors+=proof.descriptors;res.BlobPayloadBytes+=proof.payload
  }
 };return nil''',1)
a='\t\tif dv, ok, e := a.msg(3);'
assert o.count(a)==1;o=o.replace(a,'\t\tif len(blobSeen)!=len(blobFields){return fmt.Errorf("Lance missing physical Blob field mapping")}\n'+a,1)
a='\tDataFiles, DeletionFiles, IndexSegments int\n'
assert o.count(a)==1
o=o.replace(a,a+'\tBlobDescriptors uint64 '+chr(96)+'json:"blob_descriptors,omitempty"'+chr(96)+'\n\tBlobPayloadBytes uint64 '+chr(96)+'json:"blob_payload_bytes,omitempty"'+chr(96)+'\n',1)
o=subprocess.run(['gofmt'],input=o,text=True,capture_output=True,check=True).stdout;(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),o.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
