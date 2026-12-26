import pathlib,sys,difflib
base=pathlib.Path(sys.argv[1]);d=pathlib.Path(sys.argv[2]);s=base.read_text()
a=s.index('func hcLz4z3_analyzeFrame('); z=s.index('\nfunc hcLz4z3_put(',a)
old=s[a:z]; new=old.replace('var content []byte // this frame\'s payload so far','frameStart := pb.Len()\n\tvar content []byte // view of this frame within the accumulated output').replace('content = append(content, payload...)','pb.Write(payload)\n\t\tcontent = pb.Bytes()[frameStart:]').replace('\n\t\tpb.Write(payload)\n\t}', '\n\t}')
assert old!=new and new.count('pb.Write(payload)')==1
out=s[:a]+new+s[z:]
(d/'native.patch').write_text(''.join(difflib.unified_diff(s.splitlines(True),out.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
a0=s.index('func hcLz4z3AnalyzeFrames(');z0=s.index('\ntype hcLz4z3_descriptor',a0)
stock=s[a0:z0]+ '\n'+old
stock=stock.replace('hcLz4z3AnalyzeFrames','stockLZ4AnalyzeFrames1882').replace('hcLz4z3_analyzeFrame','stockLZ4AnalyzeFrame1882')
(d/'stock_oracle_test.go').write_text('package main\nimport ("bytes";"encoding/binary")\n'+stock+'\n')
