import java.nio.file.Path;
import java.security.MessageDigest;
import java.nio.charset.StandardCharsets;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.types.Types;
class ProduceScale {
 static void copy(FileIO io,String uri,Path dir)throws Exception{String n=uri.substring(uri.lastIndexOf('/')+1);java.nio.file.Files.createDirectories(dir);byte[] b;try(var in=io.newInputFile(uri).newStream()){b=in.readAllBytes();}Path p=dir.resolve(n);if(java.nio.file.Files.exists(p)&&!Arrays.equals(java.nio.file.Files.readAllBytes(p),b))throw new IllegalStateException("path collision");java.nio.file.Files.write(p,b);}
 public static void main(String[] args)throws Exception{
  Path src=Path.of(args[0]),inputs=Path.of(args[1]),out=Path.of(args[2]).resolve("scale_v3");var cat=new InMemoryCatalog();cat.initialize("zeros3-scale-proof",Map.of("warehouse","memory://warehouse"));var ns=Namespace.of("proof");cat.createNamespace(ns);var schema=new Schema(Types.NestedField.required(1,"i",Types.IntegerType.get()));var spec=PartitionSpec.builderFor(schema).identity("i").build();Table t=cat.createTable(TableIdentifier.of(ns,"scale_v3"),schema,spec,Map.of("format-version","2","commit.manifest.min-count-to-merge","1000"));var io=(InMemoryFileIO)t.io();String[] names={"00000-0-153001a8-dc43-4e8b-ad61-b691a1754e16-0-00001.parquet","00000-1-e55b64a3-1aa3-4a3c-87a1-cd3d2988c499-0-00001.parquet","00000-2-d67e29ee-b654-4420-a7a5-9d7964ffd9c9-0-00001.parquet"};byte[][] bodies=new byte[3][];for(int j=0;j<3;j++)bodies[j]=java.nio.file.Files.readAllBytes(src.resolve(names[j]));var map=new ArrayList<String>();var dels=new ArrayList<DeleteFile>();
  for(int chunk=0;chunk<9;chunk++){
   if(chunk==8){var delta=t.newRowDelta();for(int i=1;i<=3;i++){byte[] b=java.nio.file.Files.readAllBytes(inputs.resolve("eq"+i+".parquet"));String u=t.location()+"/data/eq"+i+".parquet";io.addFile(u,b);var d=FileMetadata.deleteFileBuilder(spec).ofEqualityDeletes(1).withPath(u).withPartitionPath("i="+i).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build();delta.addDeletes(d);dels.add(d);}delta.commit();t.updateProperties().set("format-version","3").commit();}
   var app=t.newFastAppend();int count=chunk==8?30:512;for(int j=0;j<count;j++){int n=chunk*512+j,i=n%3;String name=String.format(Locale.ROOT,"f%05d.parquet",n),uri=t.location()+"/data/"+name;io.addFile(uri,bodies[i]);var f=DataFiles.builder(spec).withPath(uri).withPartitionPath("i="+(i+1)).withFormat(FileFormat.PARQUET).withFileSizeInBytes(bodies[i].length).withRecordCount(1).build();app.appendFile(f);map.add(name+"\t"+names[i]);}app.commit();
  }
  for(var s:t.snapshots()){copy(io,s.manifestListLocation(),out.resolve("metadata"));for(var m:s.allManifests(io))copy(io,m.path(),out.resolve("metadata"));var lines=new ArrayList<String>();int attachments=0;try(var tasks=t.newScan().useSnapshot(s.snapshotId()).planFiles()){for(var task:tasks){var f=task.file();var dd=new ArrayList<String>();for(var d:task.deletes())dd.add(d.location().substring(d.location().lastIndexOf('/')+1));Collections.sort(dd);attachments+=dd.size();lines.add(f.location().substring(f.location().lastIndexOf('/')+1)+"\t"+f.firstRowId()+"\t"+f.dataSequenceNumber()+"\t"+f.fileSequenceNumber()+"\t"+f.specId()+"\t"+String.join("+",dd));}}Collections.sort(lines);var h=MessageDigest.getInstance("SHA-256");for(String l:lines)h.update((l+"\n").getBytes(StandardCharsets.UTF_8));System.out.println(s.snapshotId()+"\t"+s.sequenceNumber()+"\t"+lines.size()+"\t"+attachments+"\t"+HexFormat.of().formatHex(h.digest()));}
  var meta=((BaseTable)t).operations().current();copy(io,meta.metadataFileLocation(),out.resolve("metadata"));java.nio.file.Files.writeString(out.resolve("metadata/current.txt"),meta.metadataFileLocation().substring(meta.metadataFileLocation().lastIndexOf('/')+1)+"\n");java.nio.file.Files.write(out.resolve("data-map.tsv"),map);for(var d:dels)copy(io,d.location(),out.resolve("data"));cat.close();
 }
}
