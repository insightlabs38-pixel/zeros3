import java.nio.file.Path;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.types.Types;

class ProduceBranch {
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
  static void run(Path root,Path out,String name,int initial)throws Exception {
    var cat=new InMemoryCatalog();cat.initialize("zeros3-iceberg-proof",Map.of("warehouse","memory://warehouse"));
    var ns=Namespace.of("proof");cat.createNamespace(ns);var schema=new Schema(Types.NestedField.required(1,"i",Types.IntegerType.get()));
    var spec=PartitionSpec.unpartitioned();
    Table table=cat.createTable(TableIdentifier.of(ns,name),schema,spec,Map.of("format-version","2","commit.manifest.min-count-to-merge","1000"));
    var io=(InMemoryFileIO)table.io();var files=new ArrayList<DataFile>();
    String[] source={"00000-0-153001a8-dc43-4e8b-ad61-b691a1754e16-0-00001.parquet","00000-1-e55b64a3-1aa3-4a3c-87a1-cd3d2988c499-0-00001.parquet","00000-2-d67e29ee-b654-4420-a7a5-9d7964ffd9c9-0-00001.parquet"};
    for(int j=0;j<source.length;j++){
      byte[] b=java.nio.file.Files.readAllBytes(root.resolve(source[j]));String uri=table.location()+"/data/"+source[j];io.addFile(uri,b);
      var f=DataFiles.builder(spec).withPath(uri).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build();files.add(f);if(j<2)table.newFastAppend().appendFile(f).commit();
    }
    long prior=table.currentSnapshot().snapshotId();table.manageSnapshots().createBranch("left",prior).createBranch("right",prior).commit();
    table.updateProperties().set("format-version","3").commit();
    table.newFastAppend().toBranch("left").appendFile(files.get(2)).commit();
    table.newFastAppend().toBranch("right").appendFile(files.get(2)).commit();
    Path dest=out.resolve(name);for(var f:files)copy(io,f.location(),dest.resolve("data"));
    for(var snap:table.snapshots()){
      copy(io,snap.manifestListLocation(),dest.resolve("metadata"));
      for(var m:snap.allManifests(io))copy(io,m.path(),dest.resolve("metadata"));
      ArrayList<String> live=new ArrayList<>();try(var tasks=table.newScan().useSnapshot(snap.snapshotId()).planFiles()){for(var task:tasks){var f=task.file();String n=f.location().substring(f.location().lastIndexOf('/')+1);live.add(n+":"+f.firstRowId()+":"+f.dataSequenceNumber()+":"+f.fileSequenceNumber());}}Collections.sort(live);
      System.out.println(name+"\t"+snap.snapshotId()+"\t"+snap.sequenceNumber()+"\t"+String.join(",",live));
    }
    var meta=((BaseTable)table).operations().current();copy(io,meta.metadataFileLocation(),dest.resolve("metadata"));
    java.nio.file.Files.writeString(dest.resolve("metadata/current.txt"),meta.metadataFileLocation().substring(meta.metadataFileLocation().lastIndexOf('/')+1)+"\n");
    cat.close();
  }
  public static void main(String[] args)throws Exception{Path root=Path.of(args[0]),out=Path.of(args[1]);run(root,out,"branch_upgrade",2);}
}
