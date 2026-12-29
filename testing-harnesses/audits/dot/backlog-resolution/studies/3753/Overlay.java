package org.apache.iceberg.mumbling;
import java.nio.*;import java.nio.file.*;import java.util.*;
public class Overlay {
 static byte[] read(Path d,String name)throws Exception{return Files.readAllBytes(d.resolve(name).resolve("official.bin"));}
 static byte[] array(ByteBuffer b){byte[] raw=new byte[b.remaining()];b.duplicate().get(raw);return raw;}
 static void exact(MumblingBitmap x,MumblingBitmap y,int limit){if(x.cardinality()!=y.cardinality())throw new AssertionError("count");for(int i=0;i<limit;i++)if(x.isSet(i)!=y.isSet(i))throw new AssertionError("position");}
 public static void main(String[] args)throws Exception{
  Path root=Path.of(args[0]);for(String stem:List.of("actual-lines","actual-shard0","actual-shard1","actual-shard2","actual-shard3","actual-shard4","actual-shard5","actual-shard6","actual-shard7")){
   byte[] old=read(root,stem+"-deleted"),rep=read(root,stem+"-replaced"),expected=read(root,stem+"-union");byte[] original=old.clone();var shared=ByteBuffer.wrap(old);var base=new MumblingBitmap(shared);var replacement=new MumblingBitmap(ByteBuffer.wrap(rep));var u=new MumblingBitmap(ByteBuffer.wrap(expected));int limit=Integer.parseInt(Files.readString(root.resolve(stem+"-union").resolve("limit.txt")).trim());
   var m=base.asMutable();m.merge(replacement);byte[] got=array(m.buffer());if(!Arrays.equals(got,expected))throw new AssertionError("exact wire");
   m.merge(replacement);if(!Arrays.equals(got,array(m.buffer())))throw new AssertionError("retry");if(!Arrays.equals(original,array(shared)))throw new AssertionError("source");
   exact(new MumblingBitmap(ByteBuffer.wrap(got)),u,limit);exact(base,new MumblingBitmap(ByteBuffer.wrap(original)),limit);
   // Separate divergent mutable view of the same immutable base; no contamination.
   var sibling=base.asMutable();sibling.set(limit-1);if(!Arrays.equals(original,array(shared))||!sibling.isSet(limit-1)||!Arrays.equals(got,array(m.buffer())))throw new AssertionError("sibling");
   System.out.printf("%s count=%d+%d=%d wire=%d+%d→%d exact immutable/retry/sibling%n",stem,base.cardinality(),replacement.cardinality(),m.cardinality(),old.length,rep.length,got.length);
  }
 }
}
