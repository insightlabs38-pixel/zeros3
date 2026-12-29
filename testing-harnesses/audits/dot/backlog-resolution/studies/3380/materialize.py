import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
def one(a,b):
 global s
 if s.count(a)!=1:raise RuntimeError((a,s.count(a)))
 s=s.replace(a,b,1)
one('"compress/flate"','"compress/flate"\n "compress/zlib"')
one('format == "vmdk" || format == ""','format=="vmdk"||format=="vmdk-stream"||format==""')
one('} else if candidate == "vmdk" {\n\t\t\td, e = imgVMDKParse(f)\n\t\t}', '}else if candidate=="vmdk"||candidate=="vmdk-stream"{d,e=imgVMDKParse(f);if e==nil&&candidate=="vmdk-stream"&&d.format!="vmdk-stream"{return imgBad(f.name,"VMDK stream format required")}}')
one('f.cl = 16\n\t\t\treturn nil','f.cl=16\n if d.format=="vmdk-stream"{f.cl=uint(bits.TrailingZeros64(uint64(d.block)))}\n return nil')
one('func (f *imgFile) unpack(dst, buf []byte, e uint64) ([]byte, error) {','func (f *imgFile) unpack(dst,buf []byte,e uint64)([]byte,error){\n if f.virtual!=nil&&f.virtual.format=="vmdk-stream"{return nil,imgVMDKUnpack(f,dst,int64(e))}')
one('if string(h[:4]) != "KDMV" || (ver != 1 && ver != 2) || flags&^uint32(7) != 0 || ver == 1 && flags&4 != 0 || h[72] != 0 || binary.LittleEndian.Uint16(h[77:]) != 0 || flags&1 != 0 && !bytes.Equal(h[73:77], []byte{10, 32, 13, 10}) {','stream:=ver==3&&flags==0x30003&&binary.LittleEndian.Uint16(h[77:])==1\n plain:=(ver==1||ver==2)&&flags&^uint32(7)==0&&!(ver==1&&flags&4!=0)&&binary.LittleEndian.Uint16(h[77:])==0\n if string(h[:4])!="KDMV"||!stream&&!plain||h[72]!=0||flags&1!=0&&!bytes.Equal(h[73:77],[]byte{10,32,13,10}){')
one('size, block := int64(cap*512), int64(grain*512)\n\traw, e := imgVirtualRead','size,block:=int64(cap*512),int64(grain*512)\n if stream&&block>imgBatch{return nil,imgBad(f.name,"VMDK compressed grain exceeds native decode batch")}\n raw,e:=imgVirtualRead')
one('if v != "\\"monolithicSparse\\"" {','if !stream&&v!="\\"monolithicSparse\\""||stream&&v!="\\"streamOptimized\\""{')
one('d := &imgVirtualDisk{format: "vmdk", size: size, block: block}','d:=&imgVirtualDisk{format:"vmdk",size:size,block:block};if stream{d.format="vmdk-stream"}')
one('if k >= ng || v < over || v >= sectors || grain > sectors-v {','if k>=ng||v<over||v>=sectors||!stream&&grain>sectors-v{')
one('rs = append(rs, VolumeRange{off, block})\n\t\t\td.blocks = append(d.blocks, imgVirtualBlock{guest: guest, n: min(block, size-guest), host: off, bitmap: -1})','physical:=block\n if stream{mark,e:=imgVirtualRead(f,off,12);if e!=nil{return nil,e};n:=int64(binary.LittleEndian.Uint32(mark[8:]));if binary.LittleEndian.Uint64(mark)!=k*grain||n==0||n>f.size-off-12{return nil,imgBad(f.name,"VMDK compressed grain marker")};physical=(12+n+511)&^511}\n rs=append(rs,VolumeRange{off,physical});d.blocks=append(d.blocks,imgVirtualBlock{guest:guest,n:min(block,size-guest),host:off,bitmap:-1})')
one('if cur.n > 0 && cur.off+cur.n == x.off && cur.kind == x.kind && (x.kind != volData || cur.host+cur.n == x.host) {','if cur.n>0&&!cur.packed&&!x.packed&&cur.off+cur.n==x.off&&cur.kind==x.kind&&(x.kind!=volData||cur.host+cur.n==x.host){')
one('if b.bitmap < 0 {\n\t\t\tif e := emit(imgExt{off: at, n: hi - at, kind: volData, file: f, host: b.host + at - b.guest}); e != nil {','if b.bitmap<0{\n x:=imgExt{off:at,n:hi-at,kind:volData,file:f,host:b.host+at-b.guest}\n if d.format=="vmdk-stream"{x.packed=true;x.host=b.host;x.skip=at-b.guest}\n if e:=emit(x);e!=nil{')
one('if x.kind == volData {\n\t\t\tfor at := int64(0); at < x.n; {','if x.kind==volData{\n if x.packed{buf=slices.Grow(buf[:0],int(d.block))[:d.block];if _,e:=st.file.unpack(buf,nil,uint64(x.host));e!=nil{return e};h.Write(buf[x.skip:x.skip+x.n]);return nil}\n for at:=int64(0);at<x.n;{')
s+='\n'+p.joinpath('unpack.go.txt').read_text();s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
