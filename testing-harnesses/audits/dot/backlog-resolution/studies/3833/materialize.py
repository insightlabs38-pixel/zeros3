import pathlib,sys,subprocess,difflib
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();s=old
a=s.index('func EncodeMumblingBitmap(');b=s.index('func mumblingAppendBits(',a);part=s[a:b]
start=part.index('out := []byte{1, byte(len(positions))')
end=part.rindex('return out, nil')
helper=part[start:end+len('return out, nil')].replace('len(positions)','total')
assert 'byte(n)' in helper and 'n := len(desc)' not in helper
replace=part[:start]+'return mumblingEncodeParts(ctx,desc,payload,len(positions))\n}\n\nfunc mumblingEncodeParts(ctx context.Context,desc,payload []byte,total int)([]byte,error){\n n:=len(desc)\n'+helper+'\n}\n\n'
s=s[:a]+replace+s[b:]+'\n'+p.joinpath('builder.go.txt').read_text()
s=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=s.encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
