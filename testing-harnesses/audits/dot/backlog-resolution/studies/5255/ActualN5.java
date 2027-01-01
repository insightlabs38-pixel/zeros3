import java.nio.*;
import java.nio.file.*;
import java.util.*;
import org.janelia.saalfeldlab.n5.*;

class ActualN5 {
    static final long[] dims={8,8,1797,2};
    static final int[] block={3,5,31,2};
    static int at(int x,int y,int z,int c){return (((x*8)+y)*1797+z)*2+c;}
    public static void main(String[] args)throws Exception{
        ByteBuffer b=ByteBuffer.wrap(Files.readAllBytes(Path.of(args[0]))).order(ByteOrder.LITTLE_ENDIAN);
        short[] values=new short[b.remaining()/2];b.asShortBuffer().get(values);
        if(values.length!=8*8*1797*2)throw new IllegalStateException("source");
        for(String kind: List.of("raw","gzip")){
            Path root=Path.of(args[1],kind);Files.createDirectories(root);
            N5FSWriter w=new N5FSWriter(root.toString());
            Compression comp=kind.equals("raw")?new RawCompression():new GzipCompression(6);
            w.createDataset("data",dims,block,DataType.UINT16,comp);
            DatasetAttributes attr=w.getDatasetAttributes("data");
            int count=0,missing=0,clipped=0;
            for(int gx=0;gx<3;gx++)for(int gy=0;gy<2;gy++)for(int gz=0;gz<58;gz++){
                long[] grid={gx,gy,gz,0};
                int[] shape={Math.min(block[0],8-gx*block[0]),Math.min(block[1],8-gy*block[1]),Math.min(block[2],1797-gz*block[2]),2};
                short[] data=new short[shape[0]*shape[1]*shape[2]*shape[3]];boolean nonzero=false;int i=0;
                for(int c=0;c<shape[3];c++)for(int z=0;z<shape[2];z++)for(int y=0;y<shape[1];y++)for(int x=0;x<shape[0];x++){
                    short v=values[at(x+gx*block[0],y+gy*block[1],z+gz*block[2],c)];data[i++]=v;nonzero|=v!=0;
                }
                if(!nonzero){missing++;continue;}
                w.writeBlock("data",attr,new ShortArrayDataBlock(shape,grid,data));
                DataBlock<?> observed=w.readBlock("data",attr,grid);
                if(observed==null||!Arrays.equals(shape,observed.getSize())||!Arrays.equals(data,(short[])observed.getData()))throw new IllegalStateException("actual clipped block");
                count++;if(!Arrays.equals(shape,block))clipped++;
            }
            System.out.printf("%s physical=%d clipped=%d missing=%d actual-java-exact=true%n",kind,count,clipped,missing);
        }
    }
}
