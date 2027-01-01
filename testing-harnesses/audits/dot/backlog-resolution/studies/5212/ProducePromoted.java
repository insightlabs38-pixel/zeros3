import java.nio.file.Path;
import java.math.BigDecimal;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.types.Types;
class ProducePromoted {
 static void copy(FileIO io,String uri,Path dir)throws Exception{
  String n=uri.substring(uri.lastIndexOf('/')+1);java.nio.file.Files.createDirectories(dir);
  byte[] b;try(var in=io.newInputFile(uri).newStream()){b=in.readAllBytes();}
  Path p=dir.resolve(n);if(java.nio.file.Files.exists(p)&&!Arrays.equals(java.nio.file.Files.readAllBytes(p),b))throw new IllegalStateException("path collision");java.nio.file.Files.write(p,b);
 }
 static PartitionData part(PartitionSpec spec,int i){
  String[] ss={"café","café","café","林",null,null,null};
  String[] ds={"12.34","12.34","-12.34","12.34","0.00",null,"0.00"};
  Double[] fs={-0.0,0.0,0.0,0.0,Double.NaN,null,Double.NaN};
  var p=new PartitionData(spec.partitionType());p.set(0,ss[i]);p.set(1,ds[i]==null?null:new BigDecimal(ds[i]));p.set(2,fs[i]);return p;
 }
 public static void main(String[] args)throws Exception{
  Path inputs=Path.of(args[0]),out=Path.of(args[1]).resolve("typed_v3");
  var cat=new InMemoryCatalog();cat.initialize("zeros3-typed-proof",Map.of("warehouse","memory://warehouse"));
  var ns=Namespace.of("proof");cat.createNamespace(ns);
  var schema=new Schema(Types.NestedField.required(1,"id",Types.IntegerType.get()),Types.NestedField.optional(2,"s",Types.StringType.get()),Types.NestedField.optional(3,"d",Types.DecimalType.of(9,2)),Types.NestedField.optional(4,"f",Types.DoubleType.get()));
  var spec=PartitionSpec.builderFor(schema).identity("s").identity("d").identity("f").build();
  Table t=cat.createTable(TableIdentifier.of(ns,"typed_v3"),schema,spec,Map.of("format-version","2","commit.manifest.min-count-to-merge","1000"));var io=(InMemoryFileIO)t.io();
  List<String> uris=new ArrayList<>();var app=t.newFastAppend();
  for(int i=0;i<7;i++){byte[] b=java.nio.file.Files.readAllBytes(inputs.resolve("data"+i+".parquet"));String u=t.location()+"/data/data"+i+".parquet";io.addFile(u,b);uris.add(u);app.appendFile(DataFiles.builder(spec).withPath(u).withPartition(part(spec,i)).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build());}
  app.commit();t.updateSchema().updateColumn("d",Types.DecimalType.of(18,2)).commit();spec=t.spec();var delta=t.newRowDelta();for(int i:new int[]{0,2,4,5}){byte[] b=java.nio.file.Files.readAllBytes(inputs.resolve("eq"+i+".parquet"));String u=t.location()+"/data/eq"+i+".parquet";io.addFile(u,b);uris.add(u);delta.addDeletes(FileMetadata.deleteFileBuilder(spec).ofEqualityDeletes(1).withPath(u).withPartition(part(spec,i)).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build());}delta.commit();
  t.updateProperties().set("format-version","3").commit();
  var add=t.newFastAppend();byte[] b=java.nio.file.Files.readAllBytes(inputs.resolve("data0.parquet"));String u=t.location()+"/data/new0.parquet";io.addFile(u,b);uris.add(u);add.appendFile(DataFiles.builder(spec).withPath(u).withPartition(part(spec,0)).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build());add.commit();
  for(var s:t.snapshots()){
   copy(io,s.manifestListLocation(),out.resolve("metadata"));for(var m:s.allManifests(io))copy(io,m.path(),out.resolve("metadata"));var lines=new ArrayList<String>();
   try(var tasks=t.newScan().useSnapshot(s.snapshotId()).planFiles()){for(var task:tasks){var f=task.file();var dd=new ArrayList<String>();for(var d:task.deletes())dd.add(d.location().substring(d.location().lastIndexOf('/')+1));Collections.sort(dd);lines.add(f.location().substring(f.location().lastIndexOf('/')+1)+"\t"+f.firstRowId()+"\t"+f.dataSequenceNumber()+"\t"+f.fileSequenceNumber()+"\t"+String.join("+",dd));}}
   Collections.sort(lines);for(String l:lines)System.out.println(s.snapshotId()+"\t"+s.sequenceNumber()+"\t"+l);
  }
  var meta=((BaseTable)t).operations().current();copy(io,meta.metadataFileLocation(),out.resolve("metadata"));java.nio.file.Files.writeString(out.resolve("metadata/current.txt"),meta.metadataFileLocation().substring(meta.metadataFileLocation().lastIndexOf('/')+1)+"\n");for(String p:uris)copy(io,p,out.resolve("data"));cat.close();
 }
}
