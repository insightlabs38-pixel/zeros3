import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text();a=s.index('type TileDBSparseColumnInfo struct {');prefix,suffix=s[:a],s[a:];prefix=prefix.replace('"compress/zlib"','"compress/bzip2"\n\t"compress/zlib"',1)
suffix=suffix.replace('Filter                                         uint8','Filter                                         uint8 // 255 denotes an ordered multi-filter chain\n\tFilters []TileDBSchemaFilter',1);suffix=suffix.replace('fixedWidth uint64\n}', 'fixedWidth uint64\n\tfilterWidth uint64\n}',1)
a=suffix.index('func tileDBSparseColumnFilter(');b=suffix.index('func tileDBSparseUniqueFields(',a);suffix=suffix[:a]+suffix[b:]
a=suffix.index('\tfilter, e := tileDBSparseColumnFilter(filters)');b=suffix.index('\tif fixedWidth > 0',a);suffix=suffix[:a]+'''\tfilterWidth := width
 switch role {case "variable", "validity": filterWidth=1;case "offsets":filterWidth=8}
 if role=="data"&&cells!=1&&(len(filters.Filters)>1||len(filters.Filters)==1&&filters.Filters[0].Kind==4){return nil,fmt.Errorf("unsupported multivalue filter chain")}
 filter,e:=tileDBPhysicalFilterPipeline(filters,filterWidth,typ,role);if e!=nil{return nil,e}
'''+suffix[b:]
old='Deleted: del != 0, Filter: filter}';assert old in suffix;suffix=suffix.replace(old,'Deleted: del != 0, Filter: filter, Filters: tileDBPhysicalCloneFilters(filters.Filters)}',1);old='fixedWidth: fixedWidth}, nil';assert old in suffix;suffix=suffix.replace(old,'fixedWidth: fixedWidth,filterWidth:filterWidth}, nil',1)
suffix=suffix.replace("(a > 0 || filter == 2)", "(a > 0 || filter == 1 || filter == 2)",1)
suffix=suffix.replace('func (v *TileDBSparseColumnView) Info() TileDBSparseColumnInfo { return v.info }','func (v *TileDBSparseColumnView) Info() TileDBSparseColumnInfo { out:=v.info;out.Filters=tileDBPhysicalCloneFilters(out.Filters);return out }',1)
a=suffix.index('func (v *TileDBSparseColumnView) ReadTile(');b=suffix.index('func (v *TileDBSparseColumnView) Close()',a);suffix=suffix[:a]+'''// ReadTile retains existing caller wire/output limits. Ordered-chain intermediate
// decode uses a derived budget equal to their saturating sum; callers needing
// more or tighter work bounds can use ReadTileWithWork directly.
func(v *TileDBSparseColumnView) ReadTile(i,maxWire,maxDecoded int64)([]byte,error){if maxWire<0||maxDecoded<0{return nil,fmt.Errorf("invalid tile budget")};work:=int64(math.MaxInt64);if maxWire<=math.MaxInt64-maxDecoded{work=maxWire+maxDecoded};return v.ReadTileWithWork(i,maxWire,maxDecoded,work)}
func(v *TileDBSparseColumnView) ReadTileWithWork(i,maxWire,maxDecoded,maxIntermediate int64)([]byte,error){
 v.mu.RLock();defer v.mu.RUnlock();if v.closed{return nil,fmt.Errorf("closed sparse column")};info,e:=v.Tile(i);if e!=nil{return nil,e};if maxWire<0||maxDecoded<0||maxIntermediate<0||info.WireBytes>maxWire||info.DecodedBytes>maxDecoded||info.WireBytes>int64(int(^uint(0)>>1))||info.DecodedBytes>int64(int(^uint(0)>>1)){return nil,fmt.Errorf("tile read budget")}
 b:=make([]byte,int(info.WireBytes));if e=tileDBReadExact(v.file,b,info.Offset);e!=nil{return nil,e};if len(b)<8{return nil,io.ErrUnexpectedEOF};count:=tileDBSparseColumnU64(b);b=b[8:];if count>uint64(len(b)/12){return nil,fmt.Errorf("tile chunks")};out:=bytes.NewBuffer(make([]byte,0,int(info.DecodedBytes)))
 for j:=uint64(0);j<count;j++{if len(b)<12{return nil,io.ErrUnexpectedEOF};n,w,m:=uint64(binary.LittleEndian.Uint32(b)),uint64(binary.LittleEndian.Uint32(b[4:])),uint64(binary.LittleEndian.Uint32(b[8:]));b=b[12:];if m>uint64(len(b))||w>uint64(len(b))-m||n>uint64(info.DecodedBytes-int64(out.Len())){return nil,fmt.Errorf("tile chunk extent")};meta,data:=b[:m],b[m:m+w];b=b[m+w:];raw,e:=tileDBPhysicalDecodeChunk(v.info.Filters,meta,data,v.filterWidth,int(n),&maxIntermediate);if e!=nil{return nil,e};if len(raw)!=int(n){return nil,fmt.Errorf("tile filter decoded extent")};out.Write(raw)}
 if len(b)!=0||int64(out.Len())!=info.DecodedBytes{return nil,fmt.Errorf("tile length mismatch")};if v.info.Role=="validity"{for _,b:=range out.Bytes(){if b>1{return nil,fmt.Errorf("validity value")}}};return out.Bytes(),nil
}
'''+suffix[b:]
# Update scope comment in old declaration; format identities and raw behavior unchanged.
suffix=suffix.replace('byte-validity RLE. No arbitrary predicate evaluation or interpreted history.','byte-validity RLE plus explicitly qualified ordered physical filters. No arbitrary predicate evaluation or interpreted history.',1)
pathlib.Path(sys.argv[2]).write_text(prefix+suffix+'\n'+pathlib.Path('studies/3061/pipeline.go.txt').read_text())
