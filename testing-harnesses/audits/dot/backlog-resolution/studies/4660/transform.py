import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
def replace(a,b):
 global s
 assert s.count(a)==1,a[:90]
 s=s.replace(a,b)
replace('type BtrfsSendV1Stream struct{Offset,Bytes int64;', 'type BtrfsSendV1Stream struct{Version uint32;Offset,Bytes int64;')
sig='func BuildBtrfsSendV1Directory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxCommand,maxMetadata int64,maxStreams,maxCommands,maxAttrs int)(*BtrfsSendV1Directory,error){'
replace(sig,sig+'return buildBtrfsSendDirectory(ctx,r,size,expected,maxSource,maxCommand,maxMetadata,maxStreams,maxCommands,maxAttrs,1)}\nfunc BuildBtrfsSendV1V2Directory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxCommand,maxMetadata int64,maxStreams,maxCommands,maxAttrs int)(*BtrfsSendV1Directory,error){return buildBtrfsSendDirectory(ctx,r,size,expected,maxSource,maxCommand,maxMetadata,maxStreams,maxCommands,maxAttrs,2)}\nfunc buildBtrfsSendDirectory(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxCommand,maxMetadata int64,maxStreams,maxCommands,maxAttrs int,maxVersion uint32)(*BtrfsSendV1Directory,error){')
replace('if string(header[:13])!="btrfs-stream\\x00"||binary.LittleEndian.Uint32(header[13:])!=1{return fail("stream version/header")};h.Write(header);s:=BtrfsSendV1Stream{Offset:start}', 'version:=binary.LittleEndian.Uint32(header[13:]);if string(header[:13])!="btrfs-stream\\x00"||version==0||version>maxVersion{return fail("stream version/header")};h.Write(header);s:=BtrfsSendV1Stream{Version:version,Offset:start};maxType,maxTag:=uint16(22),uint16(24);if version==2{maxType,maxTag=25,31}')
replace('typ==0||typ>22||','typ==0||typ>maxType||')
replace('seen:=[25]bool{}','seen:=[32]bool{}')
replace('if nAttrs>=maxAttrs||len(body)-pos<4||!addMeta(4){return fail("attribute budget")};tag:=binary.LittleEndian.Uint16(body[pos:]);count:=int(binary.LittleEndian.Uint16(body[pos+2:]));pos+=4;if tag==0||tag>24||seen[tag]||count>len(body)-pos','if nAttrs>=maxAttrs||len(body)-pos<2||!addMeta(2){return fail("attribute budget")};tag:=binary.LittleEndian.Uint16(body[pos:]);pos+=2;count:=0;if version==2&&tag==19{count=len(body)-pos}else{if len(body)-pos<2||!addMeta(2){return fail("attribute length")};count=int(binary.LittleEndian.Uint16(body[pos:]));pos+=2};if tag==0||tag>maxTag||seen[tag]||count>len(body)-pos')
replace('case 2,3,4,5,6,7,8,18,21,23,24:if count!=8', 'case 25,30,31:if count!=4{return fail("u32 extent")};case 2,3,4,5,6,7,8,18,21,23,24,26,27,28,29:if count!=8')
p.write_text(s)
