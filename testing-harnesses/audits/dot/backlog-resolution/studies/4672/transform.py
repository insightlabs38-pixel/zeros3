import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
a='cat,e:=zfsSendByrefFromDirectory(ctx,d,maxReferences);if e!=nil{return zero,e};if size>maxOutput||cat.ReferencedPayloadBytes>maxOutput-size{return bad("expanded output budget")}'
b='cat,e:=zfsSendByrefFromDirectory(ctx,d,maxReferences);if e!=nil{return zero,e};return writeZFSSendRedupDirectory(ctx,r,w,d,cat,maxOutput)\n}\nfunc writeZFSSendRedupDirectory(ctx context.Context,r io.ReaderAt,w io.Writer,d *ZFSSendDirectory,cat *ZFSSendByrefCatalog,maxOutput int64)(ZFSSendRedupReceipt,error){\n var zero ZFSSendRedupReceipt;var e error;bad:=func(msg string)(ZFSSendRedupReceipt,error){return zero,fmt.Errorf("ZFS send expansion: %s",msg)};size,expected:=d.SourceBytes,d.SourceSHA;if size>maxOutput||cat.ReferencedPayloadBytes>maxOutput-size{return bad("expanded output budget")}'
assert s.count(a)==1;s=s.replace(a,b);s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n';p.write_text(s)
