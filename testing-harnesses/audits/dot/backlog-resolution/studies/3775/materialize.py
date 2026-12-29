import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
signature='func DecodeXZSingleStream(ctx context.Context, r io.ReaderAt, size, want, maxIndex int64, maxDict int, expectedSHA256 string, w io.Writer) (res XZStreamReceipt, err error) {'
assert s.count(signature)==1
s=s.replace(signature,signature+'\n return decodeXZSingleMember(ctx,r,size,want,maxIndex,maxDict,expectedSHA256,w,false)\n}\nfunc decodeXZSingleMember(ctx context.Context,r io.ReaderAt,size,want,maxIndex int64,maxDict int,expectedSHA256 string,w io.Writer,allowUnchecked bool)(res XZStreamReceipt,err error){')
a='if check == 0 && len(wantSHA) == 0 {'
assert s.count(a)==1;s=s.replace(a,'if check == 0 && len(wantSHA) == 0 && !allowUnchecked {')
s+='\n'+p.joinpath('outer.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
