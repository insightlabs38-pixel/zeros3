import java.nio.file.Path;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.io.*;
import org.apache.iceberg.deletes.*;
import org.apache.iceberg.types.Types;

class ProduceDV {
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
    for(String n:List.of("a.parquet","b.parquet")){byte[] b=java.nio.file.Files.readAllBytes(root.resolve(n));String uri=table.location()+"/data/"+n;io.addFile(uri,b);var f=DataFiles.builder(spec).withPath(uri).withFormat(FileFormat.PARQUET).withRecordCount(3).withFileSizeInBytes(b.length).build();files.add(f);table.newFastAppend().appendFile(f).commit();}
    if(!table.location().equals("memory://warehouse/proof/dv_precedence"))throw new IllegalStateException(table.location());byte[] pb=java.nio.file.Files.readAllBytes(root.resolve("shared.parquet"));String posURI=table.location()+"/data/shared.parquet";io.addFile(posURI,pb);
    var legacy=FileMetadata.deleteFileBuilder(spec).ofPositionDeletes().withPath(posURI).withFormat(FileFormat.PARQUET).withRecordCount(2).withFileSizeInBytes(pb.length).build();table.newRowDelta().addDeletes(legacy).commit();table.updateProperties().set("format-version","3").commit();
    String dvURI=table.location()+"/data/a.puffin";var dvw=new BaseDVFileWriter(()->io.newOutputFile(dvURI),path->null);
    // Explicitly give the full union of old position A0 and newly removed A2.
    dvw.delete(files.get(0).location(),0,spec,null);dvw.delete(files.get(0).location(),2,spec,null);dvw.close();var result=dvw.result();if(result.deleteFiles().size()!=1||!result.rewrittenDeleteFiles().isEmpty())throw new IllegalStateException("DV writer result");table.newRowDelta().addDeletes(result.deleteFiles().get(0)).commit();
    Path dest=out.resolve(name);for(var f:files)copy(io,f.location(),dest.resolve("data"));copy(io,posURI,dest.resolve("data"));copy(io,dvURI,dest.resolve("data"));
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
  public static void main(String[] args)throws Exception{Path root=Path.of(args[0]),out=Path.of(args[1]);run(root,out,"dv_precedence",2);}
}
