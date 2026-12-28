import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text();s=s.replace('pqSeek // looking for a header from next on','pqSeek // looking for a header from next on\n\tpqTileGeneric // physical TileDB generic zlib chunks',1);s=s.replace('places    []pqCut           // ascending; those a chunk went past are dropped','places    []pqCut           // ascending; those a chunk went past are dropped\n\tgtEnd,gtLogical,gtChunks,gtLast int64 // bounded physical generic tile walk',1);s=s.replace('w.state == pqOn && w.next >= w.pos+int64(len(p))','(w.state == pqOn || w.state == pqTileGeneric) && w.next >= w.pos+int64(len(p))',1)
marker='\t\t\tif len(hdr) < 4 || string(hdr[:4]) != "PAR1" {';assert marker in s;s=s.replace(marker,'''            // Physical generic-tile hints only; content and exact object identity
            // are unchanged if the recognition stops on an unsupported header.
            if len(hdr)>=4 && binary.LittleEndian.Uint32(hdr)==22 {
                if len(hdr)<60&&!eof{wait();return}
                end,logical,chunks,ok:=tileGenericPhysicalStart(hdr);if !ok{w.state=pqDone;return}
                w.state,w.next,w.gtEnd,w.gtLogical,w.gtChunks=pqTileGeneric,60,end,logical,chunks
                continue
            }
'''+marker,1)
marker='\t\tcase pqSeek:\n\t\t\ti := pqHeaderLike(hdr)';assert marker in s;s=s.replace(marker,'''        case pqTileGeneric:
            if len(hdr)<30&&!eof{wait();return}
            extent,decoded,ok:=tileGenericPhysicalChunk(hdr,w.gtEnd-w.next);if !ok||w.gtChunks<=0||decoded>w.gtLogical||w.gtChunks==1&&(w.next+extent!=w.gtEnd||decoded!=w.gtLogical)||w.gtChunks>1&&w.next+extent>=w.gtEnd{w.state=pqDone;return}
            // Cut at each recorded chunk header, not at both edges of a
            // tiny framing record. Equal compressed frames retain their exact
            // framing. The existing global cut-density budget still applies.
            if w.gtLast==0{w.places=append(w.places,pqCut{w.next,1});w.gtLast=w.next}else if w.next-w.gtLast>=cdcFormatMinSegment{w.places=append(w.places,pqCut{w.next,cdcFormatMinSegment});w.gtLast=w.next}
            w.next+=extent;w.gtLogical-=decoded;w.gtChunks--
            if w.gtChunks==0||w.next==w.gtEnd{w.state=pqDone;return}
            continue
'''+marker,1)
marker='// pqHeaderLike returns the first offset in b';a=s.index(marker);s=s[:a]+'''// tileGenericPhysicalStart recognizes only actual modern generic unencrypted
// single-GZIP (zlib) physical producer tiles. This is a byte-cut hint, not
// a semantic decoder or format conformance proof. The recorded extent drives
// stream decisions, independent of upload size hints or delivery chunking.
func tileGenericPhysicalStart(p []byte)(end,logical,chunks int64,ok bool){
 if len(p)<60||binary.LittleEndian.Uint32(p)!=22||binary.LittleEndian.Uint64(p[21:])==0||p[29]!=0||binary.LittleEndian.Uint32(p[30:])!=18{return};if binary.LittleEndian.Uint32(p[34:])!=65536||binary.LittleEndian.Uint32(p[38:])!=1||p[42]!=1||binary.LittleEndian.Uint32(p[43:])!=5||p[47]!=1{return}
 wire,n,c:=binary.LittleEndian.Uint64(p[4:]),binary.LittleEndian.Uint64(p[12:]),binary.LittleEndian.Uint64(p[52:]);if wire<cdcMinChunkSize||wire>math.MaxInt64-52||n==0||n>math.MaxInt64||wire>n-n/8||c<2||c>(wire-8)/34{return};return 52+int64(wire),int64(n),int64(c),true
}
func tileGenericPhysicalChunk(p []byte,remaining int64)(extent,decoded int64,ok bool){
 if len(p)<30||remaining<34{return};orig,wire,meta:=int64(binary.LittleEndian.Uint32(p)),int64(binary.LittleEndian.Uint32(p[4:])),binary.LittleEndian.Uint32(p[8:]);if orig<=0||orig>65536||wire<6||meta!=16||wire>remaining-28||binary.LittleEndian.Uint32(p[12:])!=0||binary.LittleEndian.Uint32(p[16:])!=1||int64(binary.LittleEndian.Uint32(p[20:]))!=orig||int64(binary.LittleEndian.Uint32(p[24:]))!=wire{return};cmf,flg:=p[28],p[29];if cmf&15!=8||cmf>>4>7||(uint16(cmf)<<8|uint16(flg))%31!=0||flg&0x20!=0{return};return 28+wire,orig,true
}

'''+s[a:];pathlib.Path(sys.argv[2]).write_text(s)
