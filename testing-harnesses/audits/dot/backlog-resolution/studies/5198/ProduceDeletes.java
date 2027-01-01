import java.nio.file.Path;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.types.Types;

class ProduceDeletes {
  static void copy(FileIO io,String uri,Path dir)throws Exception {
    String name=uri.substring(uri.lastIndexOf('/')+1);
    if(name.isEmpty()||name.equals(".")||name.equals("..")||name.contains("\\"))throw new IllegalArgumentException(uri);
    java.nio.file.Files.createDirectories(dir);
    byte[] b;
    try(var in=io.newInputFile(uri).newStream()){b=in.readAllBytes();}
    Path p=dir.resolve(name);
    if(java.nio.file.Files.exists(p)&&!Arrays.equals(java.nio.file.Files.readAllBytes(p),b))throw new IllegalStateException("path collision "+p);
    java.nio.file.Files.write(p,b);
  }
  static void run(Path root,Path deleteRoot,Path out,String name,int initial)throws Exception {
    var cat=new InMemoryCatalog();cat.initialize("zeros3-iceberg-proof",Map.of("warehouse","memory://warehouse"));
    var ns=Namespace.of("proof");cat.createNamespace(ns);var schema=new Schema(Types.NestedField.required(1,"i",Types.IntegerType.get()));
    var spec=PartitionSpec.unpartitioned();
    Table table=cat.createTable(TableIdentifier.of(ns,name),schema,spec,Map.of("format-version","2","commit.manifest.min-count-to-merge","1000"));
    var io=(InMemoryFileIO)table.io();var files=new ArrayList<DataFile>();
    String[] source={"00000-0-153001a8-dc43-4e8b-ad61-b691a1754e16-0-00001.parquet","00000-1-e55b64a3-1aa3-4a3c-87a1-cd3d2988c499-0-00001.parquet","00000-2-d67e29ee-b654-4420-a7a5-9d7964ffd9c9-0-00001.parquet"};
    for(int j=0;j<source.length;j++){
      byte[] b=java.nio.file.Files.readAllBytes(root.resolve(source[j]));String uri=table.location()+"/data/"+source[j];io.addFile(uri,b);
      var f=DataFiles.builder(spec).withPath(uri).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build();files.add(f);table.newFastAppend().appendFile(f).commit();
    }
    if(!table.location().equals("memory://warehouse/proof/legacy_delete_upgrade"))throw new IllegalStateException(table.location());
    var pos=java.nio.file.Files.readAllBytes(deleteRoot.resolve("position.parquet"));var eq=java.nio.file.Files.readAllBytes(deleteRoot.resolve("equality.parquet"));
    String posURI=table.location()+"/data/position.parquet",eqURI=table.location()+"/data/equality.parquet";io.addFile(posURI,pos);io.addFile(eqURI,eq);
    var pd=FileMetadata.deleteFileBuilder(spec).ofPositionDeletes().withPath(posURI).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(pos.length).build();
    var ed=FileMetadata.deleteFileBuilder(spec).ofEqualityDeletes(1).withPath(eqURI).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(eq.length).build();
    table.newRowDelta().addDeletes(pd).addDeletes(ed).commit();
    table.updateProperties().set("format-version","3").commit();
    byte[] again=java.nio.file.Files.readAllBytes(root.resolve(source[1]));String newer=table.location()+"/data/new-value2.parquet";io.addFile(newer,again);var fresh=DataFiles.builder(spec).withPath(newer).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(again.length).build();files.add(fresh);table.newFastAppend().appendFile(fresh).commit();
    Path dest=out.resolve(name);for(var f:files)copy(io,f.location(),dest.resolve("data"));copy(io,posURI,dest.resolve("data"));copy(io,eqURI,dest.resolve("data"));
    for(var snap:table.snapshots()){
      copy(io,snap.manifestListLocation(),dest.resolve("metadata"));
      for(var m:snap.allManifests(io))copy(io,m.path(),dest.resolve("metadata"));
      ArrayList<String> live=new ArrayList<>();try(var tasks=table.newScan().useSnapshot(snap.snapshotId()).planFiles()){for(var task:tasks){var f=task.file();String n=f.location().substring(f.location().lastIndexOf('/')+1);ArrayList<String> del=new ArrayList<>();for(var dd:task.deletes())del.add(dd.location().substring(dd.location().lastIndexOf('/')+1));Collections.sort(del);live.add(n+":"+f.firstRowId()+":"+f.dataSequenceNumber()+":"+f.fileSequenceNumber()+":"+String.join("+",del));}}Collections.sort(live);
      System.out.println(name+"\t"+snap.snapshotId()+"\t"+snap.sequenceNumber()+"\t"+String.join(",",live));
    }
    var meta=((BaseTable)table).operations().current();copy(io,meta.metadataFileLocation(),dest.resolve("metadata"));
    java.nio.file.Files.writeString(dest.resolve("metadata/current.txt"),meta.metadataFileLocation().substring(meta.metadataFileLocation().lastIndexOf('/')+1)+"\n");
    cat.close();
  }
  public static void main(String[] args)throws Exception{Path root=Path.of(args[0]),deleteRoot=Path.of(args[1]),out=Path.of(args[2]);run(root,deleteRoot,out,"legacy_delete_upgrade",2);}
}
