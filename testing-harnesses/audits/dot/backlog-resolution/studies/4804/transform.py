import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();start=old.index('func ReadPostgresToastRange(');end=old.index('\n',start);line=old[start:end];marker=';v,ok:=a.Values[p.ValueID]'
assert marker in line
# Preserve the exact prior public range contract; share only the storage-span
# implementation with the explicit compressed-wire interface.
prefix,body=line.split(marker,1)
guard=prefix.replace('func ReadPostgresToastRange(ctx context.Context,r io.ReaderAt,d *PostgresPageDirectory,a *PostgresToastDirectory,p PostgresToastPointer,off,n,maxPhysical,maxOutput int64)(PostgresToastRange,error){','func ReadPostgresToastRange(ctx context.Context,r io.ReaderAt,d *PostgresPageDirectory,a *PostgresToastDirectory,p PostgresToastPointer,off,n,maxPhysical,maxOutput int64)(PostgresToastRange,error){')
guard=guard+';return postgresReadStoredToastRange(ctx,r,d,a,p.ToastOID,p.ValueID,p.ExternalBytes,off,n,maxPhysical,maxOutput)}'
shared='func postgresReadStoredToastRange(ctx context.Context,r io.ReaderAt,d *PostgresPageDirectory,a *PostgresToastDirectory,oid,id,size uint32,off,n,maxPhysical,maxOutput int64)(PostgresToastRange,error){bad:=func(msg string)(PostgresToastRange,error){return PostgresToastRange{},fmt.Errorf("PostgreSQL TOAST range: %s",msg)};if ctx==nil||r==nil||d==nil||a==nil||a.SourceSHA!=d.SourceSHA||oid!=a.ToastOID||off<0||n<0||off>int64(size)||n>int64(size)-off||n>maxOutput||n>int64(math.MaxInt)||maxPhysical<0{return bad("stored range identity/budget")};v,ok:=a.Values[id]'+body.replace('p.ExternalBytes','size')
s=old[:start]+guard+'\n'+shared+old[end:]+'\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n';pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
