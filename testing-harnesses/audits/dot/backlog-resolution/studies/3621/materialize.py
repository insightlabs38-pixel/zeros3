import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();i=old.index('func decodeZstdStream(');original=old[i:]
# 3573 appends its stream decoder as the final function.
assert original.rstrip().endswith('}');stock=original.replace('func decodeZstdStream(', 'func decodeZstdStreamStock3621(',1)
p.joinpath('stock_oracle_test.go').write_text('package main\nimport("bufio";"context";"encoding/binary";"io")\n'+stock)
s=original
a='''hist.shortFrame = 0
		if fh.hasFCS && fh.fcs <= uint64(lim.MaxFrameDecoded) {
			hist.shortFrame = int64(fh.fcs)
		}'''
b='''frameBudget:=min(want-res.Decoded,lim.MaxFrameDecoded)
 if fh.hasFCS{frameBudget=min(frameBudget,int64(fh.fcs))}
 hist.shortFrame=frameBudget'''
assert a in s;s=s.replace(a,b,1)
a='''hist.reserve(bmax)
			start := len(hist.buf)'''
b='''outMax:=int(min(int64(bmax),want-res.Decoded,frameBudget-frame))
 if outMax<0{return res,repZScorrupt("decoded size")}
 if (typ==repZSBlockRaw||typ==repZSBlockRLE)&&size>outMax{return res,repZScorrupt("decoded size")}
 hist.reserve(outMax)
 start := len(hist.buf)'''
assert a in s;s=s.replace(a,b,1)
a='l, e := repZSdecodeLiterals(&x.lit, lits)';assert a in s;s=s.replace(a,'if x.lit.regen>outMax{return res,repZScorrupt("decoded literal size")}\n'+a,1)
a='hist.exec(trip, l, &recent, bmax)';assert a in s;s=s.replace(a,'hist.exec(trip, l, &recent, outMax)',1)
new=subprocess.check_output(['/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'],input=(old[:i]+s).encode()).decode();p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
