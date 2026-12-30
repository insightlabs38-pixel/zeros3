import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
sig='func ReadPostgresWALRecord(ctx context.Context,r io.ReaderAt,d *PostgresWALDirectory,lsn uint64,maxPhysical,maxRecord int64)(PostgresWALRecordReceipt,error){'
assert s.count(sig)==1
s=s.replace(sig,sig+'return postgresReadWALRecordSources(ctx,r,d,lsn,maxPhysical,maxRecord,nil)}\nfunc postgresReadWALRecordSources(ctx context.Context,r io.ReaderAt,d *PostgresWALDirectory,lsn uint64,maxPhysical,maxRecord int64,next func(uint64)(io.ReaderAt,*PostgresWALDirectory,error))(PostgresWALRecordReceipt,error){')
oldloop='block++;if uint64(block)>=uint64(len(d.Pages)){return bad("record requires following segment")};q=d.Pages[block]'
newloop='block++;if uint64(block)>=uint64(len(d.Pages)){if next==nil{return bad("record requires following segment")};r,d,e=next(d.Start+uint64(d.SourceBytes));if e!=nil{return PostgresWALRecordReceipt{},e};block=0};q=d.Pages[block]'
assert s.count(oldloop)==1;s=s.replace(oldloop,newloop)
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n';pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
