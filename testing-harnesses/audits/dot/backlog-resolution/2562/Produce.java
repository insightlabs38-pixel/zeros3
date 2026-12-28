import java.io.*;
import java.nio.file.*;
import java.util.Arrays;
import net.jpountz.lz4.LZ4BlockOutputStream;
import net.jpountz.lz4.LZ4BlockInputStream;
class Produce {
 public static void main(String[] args) throws Exception {
  int count=0;
  for(String line:Files.readAllLines(Path.of(args[0]))) {
   String[] f=line.split("\t");Path src=Path.of(f[0]),dst=Path.of(f[1]);int header=Integer.parseInt(f[2]),block=Integer.parseInt(f[3]);
   byte[] in=Files.readAllBytes(src),raw=Arrays.copyOfRange(in,header,in.length);ByteArrayOutputStream bos=new ByteArrayOutputStream();
   try(LZ4BlockOutputStream out=new LZ4BlockOutputStream(bos,block)){out.write(raw);}
   byte[] coded=bos.toByteArray(),decoded;
   try(LZ4BlockInputStream r=new LZ4BlockInputStream(new ByteArrayInputStream(coded))){decoded=r.readAllBytes();}
   if(!Arrays.equals(raw,decoded))throw new IOException("producer roundtrip differs");
   Files.createDirectories(dst.getParent());try(OutputStream os=Files.newOutputStream(dst)){os.write(in,0,header);os.write(coded);}
   count++;
  }
  System.out.println("actual Java LZ4BlockOutputStream/InputStream roundtrip streams="+count);
 }
}
