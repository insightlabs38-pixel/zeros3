def transform(s):
 a=s.index('func BuildF2FSSelectedDirectory');z=s.index('// ReadF2FSSelectedRange',a);t=s[a:z];i=t.index('hash,e:=f2fsPhysicalDigest');j=t.index(' seen:=map[uint32]bool',i)
 body=t[i:j]
 helper='''type f2fsSelectedContext struct{reader *f2fsPhysicalReader;directory *F2FSSelectedDirectory;node func(uint32,uint32,uint32)([]byte,F2FSNodeReceipt,error);main,blocks uint64;root,seed uint32}
func f2fsSelectedOpen(ctx context.Context,r io.ReaderAt,size int64,expected [32]byte,maxSource,maxMeta int64,maxNodes int)(*f2fsSelectedContext,error){
 fail:=func(s string)(*f2fsSelectedContext,error){return nil,fmt.Errorf("F2FS selected: %s",s)}
 if size<8192||size%4096!=0||size>maxSource||maxMeta<0||maxNodes<=0||expected==([32]byte{}){return fail("source or budget")};'''+body+'''return &f2fsSelectedContext{a,out,node,main,blocks,u(sb[96:]),f2fsPhysicalCRC(math.MaxUint32,sb[108:124])},nil
}
'''
 t=t[:i]+'''c,e:=f2fsSelectedOpen(ctx,r,size,expected,maxSource,maxMeta,maxNodes);if e!=nil{return nil,e};a,out,node,main,blocks,seed:=c.reader,c.directory,c.node,c.main,c.blocks,c.seed;feature:=out.Feature;u:=binary.LittleEndian.Uint32;u64:=binary.LittleEndian.Uint64;u16:=binary.LittleEndian.Uint16
'''+t[j:]
 t=t.replace(';seed:=f2fsPhysicalCRC(math.MaxUint32,sb[108:124])','')
 return s[:a]+helper+t+s[z:]
