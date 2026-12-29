package org.apache.iceberg.mumbling;
import java.nio.*;import java.nio.file.*;
public class Descriptor {
 public static void main(String[] args)throws Exception{
  for(int i=0;i<args.length;i++){byte[] bytes=Files.readAllBytes(Path.of(args[i]));try{var b=new MumblingBitmap(ByteBuffer.wrap(bytes));int count=0;for(int n=0;n<256;n++)if(b.isSet(n))count++;System.out.println(i+" count="+count+" declared="+b.cardinality());}catch(RuntimeException e){System.out.println(i+" refused="+e.getClass().getSimpleName());}}
 }
}
