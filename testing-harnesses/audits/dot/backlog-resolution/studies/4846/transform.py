import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
assert s.count('type PostgresWALRecordReceipt struct{LSN,Prev uint64;')==1
s=s.replace('type PostgresWALRecordReceipt struct{LSN,Prev uint64;', 'type PostgresWALRecordReceipt struct{LSN,Prev,EndLSN uint64;')
marker='left-=take;if left==0{break};block++'
assert s.count(marker)==1;s=s.replace(marker,'left-=take;if left==0{out.EndLSN=d.Start+uint64(block)*8192+uint64(offset+take);break};block++')
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n';pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
