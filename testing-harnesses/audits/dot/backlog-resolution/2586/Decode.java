import java.io.*;
import java.nio.file.*;
import net.jpountz.lz4.LZ4BlockInputStream;
class Decode {
 public static void main(String[] args) throws Exception {
  long decoded=0;int n=0;
  for(String l:Files.readAllLines(Path.of(args[0]))){
   String[] f=l.split("\t");Path dst=Path.of(f[1]);int h=Integer.parseInt(f[2]);
   byte[] src=Files.readAllBytes(Path.of(f[0]));Files.createDirectories(dst.getParent());
   try(LZ4BlockInputStream in=new LZ4BlockInputStream(new ByteArrayInputStream(src,h,src.length-h));
       OutputStream out=Files.newOutputStream(dst)){out.write(src,0,h);decoded+=in.transferTo(out);}
   n++;
  }
  System.out.println("actual Java independently decoded streams="+n+" bytes="+decoded);
 }
}
