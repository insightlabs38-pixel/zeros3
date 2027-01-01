type ZstdSeekableOptions struct{MaxIndexBytes,MaxFrameBytes,MaxDecodedFrameBytes,MaxVerifyBytes int64}
type ZstdSeekableInfo struct{
 Tree string `json:"tree"`;TreeGeneration uint64 `json:"tree_generation"`;TreeCommitment,Path string
 FileBytes,DecodedBytes,IndexBytes,IndexCharge,VerificationReadBytes,MaxCompressedFrame,MaxDecodedFrame int64
 Frames,SkippableFrames,EmptyFrames int64;Checksums bool;PlainSHA256 string
}
type zsfEntry struct{co,uo,csize,dsize int64;hash uint32}
type ZstdSeekableReader struct{mu sync.RWMutex;reader *FileTreeReader;file *FileTreeFileReader;info ZstdSeekableInfo;entries []zsfEntry}
func zsfErr(s string)error{return fmt.Errorf("seekable zstd: %s",s)}
func zsfRead(f *FileTreeFileReader,off,n int64)([]byte,error){if off<0||n<0||n>math.MaxInt||off>f.Info.Size||n>f.Info.Size-off{return nil,zsfErr("source extent")};b:=make([]byte,int(n));if n==0{return b,nil};k,e:=f.ReadAt(b,off);if e!=nil||k!=len(b){return nil,errors.Join(e,io.ErrUnexpectedEOF)};return b,nil}
func zsfDecode(f *FileTreeFileReader,x zsfEntry,checks bool)([]byte,bool,error){
 b,e:=zsfRead(f,x.co,x.csize);if e!=nil{return nil,false,e};if len(b)<4{return nil,false,zsfErr("frame prefix")}
 magic:=binary.LittleEndian.Uint32(b);skip:=magic&0xfffffff0==0x184d2a50;var plain []byte
 if skip{if len(b)<8||x.dsize!=0||uint64(binary.LittleEndian.Uint32(b[4:]))+8!=uint64(len(b)){return nil,false,zsfErr("skippable frame extent")}}else{
  n,e:=imgZstdFrame(b);if e!=nil||n!=len(b){return nil,false,zsfErr("exact standard frame extent")}
  plain,e=pqUnzstdCheck(b,int(x.dsize),nil,true);if e!=nil||int64(len(plain))!=x.dsize{return nil,false,errors.Join(e,zsfErr("decoded frame length"))}
 }
 if checks{h:=repZSnewXXH64();h.write(plain);if uint32(h.sum())!=x.hash{return nil,false,zsfErr("seek table checksum")}}
 return plain,skip,nil
}
// FileTreeOpenZstdSeekable verifies the full decoded geometry once, retaining a
// pinned immutable file and bounded directory. Arbitrary unverified external
// table offsets are never used as authoritative decoded coordinates.
func(s *Store)FileTreeOpenZstdSeekable(ctx context.Context,tree string,gen uint64,p string,o ZstdSeekableOptions)(*ZstdSeekableReader,error){
 if ctx==nil{return nil,zsfErr("context required")};if e:=ctx.Err();e!=nil{return nil,e}
 if o.MaxIndexBytes==0{o.MaxIndexBytes=64<<20};if o.MaxFrameBytes==0{o.MaxFrameBytes=64<<20};if o.MaxDecodedFrameBytes==0{o.MaxDecodedFrameBytes=64<<20}
 if o.MaxIndexBytes<17||o.MaxIndexBytes>math.MaxInt||o.MaxFrameBytes<1||o.MaxFrameBytes>math.MaxInt||o.MaxDecodedFrameBytes<1||o.MaxDecodedFrameBytes>int64(math.MaxInt)-(1<<20)||o.MaxVerifyBytes<0{return nil,zsfErr("invalid resource budget")}
 rd,e:=s.FileTreeOpenReader(tree,gen);if e!=nil{return nil,e};good:=false;defer func(){if !good{rd.Close()}}()
 f,e:=rd.Open(p);if e!=nil{return nil,e};size:=f.Info.Size;if size<17||size>math.MaxInt64-9||o.MaxVerifyBytes>0&&size>o.MaxVerifyBytes{return nil,zsfErr("source verification budget or size")}
 foot,e:=zsfRead(f,size-9,9);if e!=nil{return nil,e};desc:=foot[4];if binary.LittleEndian.Uint32(foot[5:])!=0x8f92eab1||desc&0x7c!=0{return nil,zsfErr("seek table footer")};checks:=desc&128!=0;count:=int64(binary.LittleEndian.Uint32(foot));width:=int64(8);if checks{width=12}
 body:=count*width+9;tableBytes:=body+8
 if body>math.MaxUint32||tableBytes>size||tableBytes>o.MaxIndexBytes||count>(o.MaxIndexBytes-tableBytes)/64{return nil,zsfErr("seek directory budget or extent")}
 table,e:=zsfRead(f,size-tableBytes,tableBytes);if e!=nil{return nil,e};if binary.LittleEndian.Uint32(table)!=0x184d2a5e||int64(binary.LittleEndian.Uint32(table[4:]))!=body||!bytes.Equal(table[len(table)-9:],foot){return nil,zsfErr("seek table header")}
 z:=&ZstdSeekableReader{reader:rd,file:f,entries:make([]zsfEntry,0,int(count)),info:ZstdSeekableInfo{Tree:rd.root.Tree,TreeGeneration:rd.root.Gen,TreeCommitment:fmt.Sprintf("%x",rd.root.commit),Path:p,FileBytes:size,IndexBytes:tableBytes,IndexCharge:tableBytes+count*64,VerificationReadBytes:size+9,Frames:count,Checksums:checks}}
 var co,uo int64;for i:=int64(0);i<count;i++{row:=table[8+i*width:];c,d:=int64(binary.LittleEndian.Uint32(row)),int64(binary.LittleEndian.Uint32(row[4:]));if c<=0||c>o.MaxFrameBytes||d>o.MaxDecodedFrameBytes||c>size-tableBytes-co||d>math.MaxInt64-uo{return nil,zsfErr("seek table frame extent or budget")};x:=zsfEntry{co:co,uo:uo,csize:c,dsize:d};if checks{x.hash=binary.LittleEndian.Uint32(row[8:])};z.entries=append(z.entries,x);co+=c;uo+=d;z.info.MaxCompressedFrame=max(z.info.MaxCompressedFrame,c);z.info.MaxDecodedFrame=max(z.info.MaxDecodedFrame,d)}
 if co!=size-tableBytes{return nil,zsfErr("incomplete physical coverage")};z.info.DecodedBytes=uo
 h:=sha256.New();for _,x:=range z.entries{if e=ctx.Err();e!=nil{return nil,e};a,skip,e:=zsfDecode(f,x,checks);if e!=nil{return nil,e};if skip{z.info.SkippableFrames++}else if x.dsize==0{z.info.EmptyFrames++};h.Write(a)}
 z.info.PlainSHA256=fmt.Sprintf("%x",h.Sum(nil));good=true;return z,nil
}
func(z *ZstdSeekableReader)Info()ZstdSeekableInfo{z.mu.RLock();defer z.mu.RUnlock();return z.info}
func(z *ZstdSeekableReader)Size()int64{return z.Info().DecodedBytes}
func(z *ZstdSeekableReader)Close()error{z.mu.Lock();defer z.mu.Unlock();if z.reader==nil{return nil};e:=z.reader.Close();z.reader=nil;z.file=nil;return e}
func(z *ZstdSeekableReader)rangeLocked(ctx context.Context,off,n int64,emit func([]byte)error)error{
 if z.reader==nil{return zsfErr("closed view")};if ctx==nil||off<0||n<0||off>z.info.DecodedBytes||n>z.info.DecodedBytes-off{return zsfErr("decoded range")}
 if e:=ctx.Err();e!=nil{return e};if n==0{return nil};end:=off+n
 i:=sort.Search(len(z.entries),func(i int)bool{x:=z.entries[i];return x.uo+x.dsize>off})
 for off<end&&i<len(z.entries){if e:=ctx.Err();e!=nil{return e};x:=z.entries[i];i++;if x.dsize==0{continue};if off<x.uo||off>=x.uo+x.dsize{return zsfErr("decoded geometry")};a,_,e:=zsfDecode(z.file,x,z.info.Checksums);if e!=nil{return e};hi:=min(end,x.uo+x.dsize);if e=emit(a[off-x.uo:hi-x.uo]);e!=nil{return e};off=hi}
 if off!=end{return io.ErrUnexpectedEOF};return nil
}
// ReadAt returns canonical decoded bytes from the verified source generation.
func(z *ZstdSeekableReader)ReadAt(p []byte,off int64)(int,error){
 z.mu.RLock();defer z.mu.RUnlock();if z.reader==nil{return 0,zsfErr("closed view")}
 p,eof:=ftClampRead(p,off,z.info.DecodedBytes);if len(p)==0{return 0,eof};n:=0;e:=z.rangeLocked(context.Background(),off,int64(len(p)),func(b []byte)error{n+=copy(p[n:],b);return nil});if e!=nil{return n,e};return n,eof
}
// WriteRange streams one exact decoded range, one selected frame at a time.
func(z *ZstdSeekableReader)WriteRange(ctx context.Context,w io.Writer,off,n int64)error{
 if w==nil{return zsfErr("writer required")};z.mu.RLock();defer z.mu.RUnlock();return z.rangeLocked(ctx,off,n,func(b []byte)error{k,e:=w.Write(b);if e==nil&&k!=len(b){return io.ErrShortWrite};return e})
}
func runZstdSeekableRead(args []string){
 f:=flag.NewFlagSet("tree zstd-seek-read",flag.ExitOnError);db:=f.String("store","./zeros3-data","offline native store");gen:=f.Uint64("gen",0,"pinned native generation");off:=f.Int64("offset",0,"decoded byte offset");length:=f.Int64("length",-1,"decoded length (-1 remainder)");receipt:=f.Bool("receipt",false,"print full source verification receipt")
 var o ZstdSeekableOptions;f.Int64Var(&o.MaxIndexBytes,"max-index-bytes",0,"estimated index memory budget");f.Int64Var(&o.MaxFrameBytes,"max-frame-bytes",0,"per compressed frame budget");f.Int64Var(&o.MaxDecodedFrameBytes,"max-decoded-frame-bytes",0,"per decoded frame budget");f.Int64Var(&o.MaxVerifyBytes,"max-verify-bytes",0,"optional full source byte budget")
 av:=recordsArgs(f,args);if len(av)!=2{treeFail(zsfErr("provide TREE PATH"))}
 treeFail(func()error{if _,e:=os.Stat(filepath.Join(*db,"FORMAT.json"));e!=nil{return e};lock,e:=acquireStoreLock(*db,false);if e!=nil{return e};defer lock.release();s,e:=OpenStoreShared(*db);if e!=nil{return e};defer s.Close();z,e:=s.FileTreeOpenZstdSeekable(context.Background(),av[0],*gen,av[1],o);if e!=nil{return e};defer z.Close();if *receipt{return ckShow(os.Stdout,z.Info())};n:=*length;if n==-1{if *off<0||*off>z.Size(){return zsfErr("decoded offset")};n=z.Size()-*off};return z.WriteRange(context.Background(),os.Stdout,*off,n)}())
}
