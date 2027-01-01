import java.nio.file.*;
import java.util.*;
import org.apache.iceberg.*;
import org.apache.iceberg.catalog.*;
import org.apache.iceberg.inmemory.*;
import org.apache.iceberg.types.Types;
class Empty {
 public static void main(String[] args)throws Exception {
  var c=new InMemoryCatalog();c.initialize("zeros3-empty-proof",Map.of("warehouse","memory://warehouse"));var ns=Namespace.of("proof");c.createNamespace(ns);var t=c.createTable(TableIdentifier.of(ns,"empty_v3"),new Schema(Types.NestedField.required(1,"i",Types.IntegerType.get())),PartitionSpec.unpartitioned(),Map.of("format-version","3"));var m=((BaseTable)t).operations().current();if(t.currentSnapshot()!=null)throw new IllegalStateException("nonempty");Path out=Path.of(args[0]);java.nio.file.Files.createDirectories(out.resolve("metadata"));String name=m.metadataFileLocation().substring(m.metadataFileLocation().lastIndexOf('/')+1);try(var in=t.io().newInputFile(m.metadataFileLocation()).newStream()){java.nio.file.Files.write(out.resolve("metadata").resolve(name),in.readAllBytes());}java.nio.file.Files.writeString(out.resolve("metadata/current.txt"),name+"\n");c.close();
 }
}
