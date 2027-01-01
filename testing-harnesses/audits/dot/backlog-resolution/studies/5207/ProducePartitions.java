import java.nio.file.Path;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.types.Types;
import org.apache.iceberg.expressions.Expressions;

class ProducePartitions {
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
  static void run(Path root,Path eqRoot,Path out,String name,int initial)throws Exception {
    var cat=new InMemoryCatalog();cat.initialize("zeros3-iceberg-proof",Map.of("warehouse","memory://warehouse"));
    var ns=Namespace.of("proof");cat.createNamespace(ns);var schema=new Schema(Types.NestedField.required(1,"i",Types.IntegerType.get()));
    var spec=PartitionSpec.unpartitioned();
    Table table=cat.createTable(TableIdentifier.of(ns,name),schema,spec,Map.of("format-version","2","commit.manifest.min-count-to-merge","1000"));
    var io=(InMemoryFileIO)table.io();var files=new ArrayList<DataFile>();var dels=new ArrayList<DeleteFile>();
    String[] src={"00000-0-153001a8-dc43-4e8b-ad61-b691a1754e16-0-00001.parquet","00000-1-e55b64a3-1aa3-4a3c-87a1-cd3d2988c499-0-00001.parquet"};
    byte[] eq=java.nio.file.Files.readAllBytes(eqRoot.resolve("equality.parquet"));
    for(int i=0;i<2;i++){byte[] b=java.nio.file.Files.readAllBytes(root.resolve(src[i]));String u=table.location()+"/data/old"+(i+1)+".parquet";io.addFile(u,b);var f=DataFiles.builder(table.spec()).withPath(u).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b.length).build();files.add(f);table.newFastAppend().appendFile(f).commit();}
    String global=table.location()+"/data/global-eq.parquet";io.addFile(global,eq);var gd=FileMetadata.deleteFileBuilder(table.spec()).ofEqualityDeletes(1).withPath(global).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(eq.length).build();dels.add(gd);table.newRowDelta().addDeletes(gd).commit();
    table.updateSpec().addField("i").commit();byte[] b2=java.nio.file.Files.readAllBytes(root.resolve(src[1]));String ident=table.location()+"/data/identity2.parquet";io.addFile(ident,b2);String idPart=table.spec().fields().get(0).name()+"=2";var d2=DataFiles.builder(table.spec()).withPath(ident).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b2.length).withPartitionPath(idPart).build();files.add(d2);table.newFastAppend().appendFile(d2).commit();
    String scoped=table.location()+"/data/scoped-eq.parquet";io.addFile(scoped,eq);var sd=FileMetadata.deleteFileBuilder(table.spec()).ofEqualityDeletes(1).withPath(scoped).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(eq.length).withPartitionPath(idPart).build();dels.add(sd);table.newRowDelta().addDeletes(sd).commit();
    table.updateProperties().set("format-version","3").commit();table.updateSpec().removeField("i").addField("i_trunc",Expressions.truncate("i",2)).commit();String trunc=table.location()+"/data/truncate2.parquet";io.addFile(trunc,b2);var d3=DataFiles.builder(table.spec()).withPath(trunc).withFormat(FileFormat.PARQUET).withRecordCount(1).withFileSizeInBytes(b2.length).withPartitionPath("i_trunc=2").build();files.add(d3);table.newFastAppend().appendFile(d3).commit();
    Path dest=out.resolve(name);for(var f:files)copy(io,f.location(),dest.resolve("data"));for(var f:dels)copy(io,f.location(),dest.resolve("data"));
    for(var snap:table.snapshots()){
      copy(io,snap.manifestListLocation(),dest.resolve("metadata"));
      for(var m:snap.allManifests(io))copy(io,m.path(),dest.resolve("metadata"));
      ArrayList<String> live=new ArrayList<>();try(var tasks=table.newScan().useSnapshot(snap.snapshotId()).planFiles()){for(var task:tasks){var f=task.file();String n=f.location().substring(f.location().lastIndexOf('/')+1);ArrayList<String> del=new ArrayList<>();for(var dd:task.deletes())del.add(dd.location().substring(dd.location().lastIndexOf('/')+1));Collections.sort(del);live.add(n+":"+f.firstRowId()+":"+f.dataSequenceNumber()+":"+f.fileSequenceNumber()+":"+f.specId()+":"+String.join("+",del));}}Collections.sort(live);
      System.out.println(name+"\t"+snap.snapshotId()+"\t"+snap.sequenceNumber()+"\t"+String.join(",",live));
    }
    var meta=((BaseTable)table).operations().current();copy(io,meta.metadataFileLocation(),dest.resolve("metadata"));
    java.nio.file.Files.writeString(dest.resolve("metadata/current.txt"),meta.metadataFileLocation().substring(meta.metadataFileLocation().lastIndexOf('/')+1)+"\n");
    cat.close();
  }
  public static void main(String[] args)throws Exception{Path root=Path.of(args[0]),eqRoot=Path.of(args[1]),out=Path.of(args[2]);run(root,eqRoot,out,"partition_evolution",2);}
}
