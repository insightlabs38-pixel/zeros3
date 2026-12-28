import java.io.*;
import java.nio.file.*;
import java.security.MessageDigest;
import java.util.HexFormat;
import net.jpountz.lz4.LZ4BlockInputStream;
class Verify {
 public static void main(String[] args) throws Exception {
  int n=0;long decoded=0;
  for(String l:Files.readAllLines(Path.of(args[0]))){
   String[] f=l.split("\t");
   byte[] source=Files.readAllBytes(Path.of(f[0]));int off=Integer.parseInt(f[1]);byte[] b;
   try(LZ4BlockInputStream in=new LZ4BlockInputStream(new ByteArrayInputStream(source,off,source.length-off))){b=in.readAllBytes();}
   if(b.length!=Integer.parseInt(f[2])||!HexFormat.of().formatHex(MessageDigest.getInstance("SHA-256").digest(b)).equals(f[3]))throw new IOException("native output mismatch");
   n++;decoded+=b.length;
  }
  System.out.println("actual independent Java LZ4BlockInputStream exact streams="+n+" decoded="+decoded);
 }
}
