import java.nio.file.Path;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.types.Types;
import org.apache.iceberg.data.parquet.GenericParquetReaders;
import org.apache.iceberg.parquet.Parquet;
import org.apache.iceberg.util.PartitionUtil;
class ProduceLineage {
 static void copy(FileIO io,String uri,Path dir)throws Exception{String n=uri.substring(uri.lastIndexOf('/')+1);java.nio.file.Files.createDirectories(dir);byte[] b;try(var in=io.newInputFile(uri).newStream()){b=in.readAllBytes();}Path p=dir.resolve(n);if(java.nio.file.Files.exists(p)&&!Arrays.equals(java.nio.file.Files.readAllBytes(p),b))throw new IllegalStateException("path collision");java.nio.file.Files.write(p,b);}
 static DataFile file(Table t,InMemoryFileIO io,Path src,String name)throws Exception{byte[] b=java.nio.file.Files.readAllBytes(src.resolve(name));String u=t.location()+"/data/"+name;io.addFile(u,b);return DataFiles.builder(PartitionSpec.unpartitioned()).withPath(u).withFormat(FileFormat.PARQUET).withRecordCount(4).withFileSizeInBytes(b.length).build();}
 public static void main(String[] args)throws Exception{
  Path src=Path.of(args[0]),out=Path.of(args[1]).resolve("lineage_v3");var cat=new InMemoryCatalog();cat.initialize("zeros3-physical-lineage",Map.of("warehouse","memory://warehouse"));var ns=Namespace.of("proof");cat.createNamespace(ns);
  var schema=new Schema(Types.NestedField.required(1,"i",Types.IntegerType.get()),Types.NestedField.optional(2,"payload",Types.StringType.get()));Table t=cat.createTable(TableIdentifier.of(ns,"lineage_v3"),schema,PartitionSpec.unpartitioned(),Map.of("format-version","3","commit.manifest.min-count-to-merge","1000"));var io=(InMemoryFileIO)t.io();
  var a=file(t,io,src,"initial.parquet");t.newFastAppend().appendFile(a).commit();
  var b=file(t,io,src,"updated.parquet");t.newOverwrite().deleteFile(a).addFile(b).commit();
  var c=file(t,io,src,"reordered.parquet");t.newRewrite().rewriteFiles(Set.of(b),Set.of(c)).commit();
  var projection=new Schema(schema.findField("i"),schema.findField("payload"),MetadataColumns.ROW_ID,MetadataColumns.LAST_UPDATED_SEQUENCE_NUMBER);
  for(var s:t.snapshots()){
   copy(io,s.manifestListLocation(),out.resolve("metadata"));for(var m:s.allManifests(io))copy(io,m.path(),out.resolve("metadata"));
   try(var tasks=t.newScan().useSnapshot(s.snapshotId()).planFiles()){for(var task:tasks){var f=task.file();System.out.println("file\t"+s.snapshotId()+"\t"+s.sequenceNumber()+"\t"+f.location().substring(f.location().lastIndexOf('/')+1)+"\t"+f.firstRowId()+"\t"+f.dataSequenceNumber()+"\t"+f.fileSequenceNumber());
     var constants=PartitionUtil.constantsMap(task);
     try(CloseableIterable<org.apache.iceberg.data.Record> records=Parquet.read(io.newInputFile(f)).project(projection).split(task.start(),task.length()).createReaderFunc(fs->GenericParquetReaders.buildReader(projection,fs,constants)).build()){
     for(var r:records){System.out.println("row\t"+s.snapshotId()+"\t"+s.sequenceNumber()+"\t"+r.getField("i")+"\t"+r.getField("payload")+"\t"+r.getField("_row_id")+"\t"+r.getField("_last_updated_sequence_number"));}}
   }}
  }
  var meta=((BaseTable)t).operations().current();copy(io,meta.metadataFileLocation(),out.resolve("metadata"));java.nio.file.Files.writeString(out.resolve("metadata/current.txt"),meta.metadataFileLocation().substring(meta.metadataFileLocation().lastIndexOf('/')+1)+"\n");for(var f:List.of(a,b,c))copy(io,f.location(),out.resolve("data"));cat.close();
 }
}
