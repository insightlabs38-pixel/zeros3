package org.apache.iceberg.mumbling;
import java.nio.*;import java.nio.file.*;import java.util.*;
public class Harness {
 static int[] positions(Path p)throws Exception{
  byte[] raw=Files.readAllBytes(p);if(raw.length%4!=0)throw new IllegalArgumentException();var b=ByteBuffer.wrap(raw).order(ByteOrder.LITTLE_ENDIAN);int[] a=new int[raw.length/4];for(int i=0;i<a.length;i++)a[i]=b.getInt();return a;
 }
 static byte[] output(ByteBuffer b){byte[] raw=new byte[b.remaining()];b.duplicate().get(raw);return raw;}
 static void check(MumblingBitmap x,int[] expected,int limit){
  if(x.cardinality()!=expected.length)throw new AssertionError("cardinality");var it=x.iterator();for(int n:expected)if(!it.hasNext()||it.nextInt()!=n)throw new AssertionError("iterator");if(it.hasNext())throw new AssertionError("iterator tail");
  for(int i=0,j=0;i<limit;i++){boolean v=j<expected.length&&expected[j]==i;if(v)j++;if(v!=x.isSet(i))throw new AssertionError("membership "+i);}
 }
 public static void main(String[] args)throws Exception{
  Path root=Path.of(args[0]);var names=Files.readAllLines(root.resolve("cases.txt"));
  for(String name:names){
   if(name.isBlank())continue;var p=root.resolve(name);int[] expected=positions(p.resolve("positions.bin"));int limit=Integer.parseInt(Files.readString(p.resolve("limit.txt")).trim());
   var b=MumblingBitmap.newMutableBitmap();for(int i:expected)b.set(i);byte[] raw=output(b.buffer());Files.write(p.resolve("official.bin"),raw);check(new MumblingBitmap(ByteBuffer.wrap(raw)),expected,limit);
   var ref=Files.readAllBytes(p.resolve("reference.bin"));check(new MumblingBitmap(ByteBuffer.wrap(ref)),expected,limit);
   System.out.printf("%s cardinality=%d official=%d reference=%d exactWire=%s%n",name,expected.length,raw.length,ref.length,Arrays.equals(raw,ref));
  }
 }
}
