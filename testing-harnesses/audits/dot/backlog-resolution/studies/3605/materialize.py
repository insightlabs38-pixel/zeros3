import pathlib,sys,subprocess,difflib,re
p=pathlib.Path(__file__).parent;old=pathlib.Path(sys.argv[1]).read_text();raw=p.parent.joinpath('3546/nar.go.txt').read_text()
gofmt='/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin/gofmt'
a=old.index('// NARView is an immutable canonical Nix Archive')
expected=subprocess.check_output([gofmt],input=('package main\n'+raw).encode()).decode().split('\n',2)[2]
assert old[a:].strip()==expected.strip(),'parent NAR section differs'
opt=subprocess.check_output(['python',str(p.parent/'3604/variant.py')],text=True)
pairs=[('NARViewScratch3603','NARView'),('NARNodeScratch3603','NARNode'),('NARFileScratch3603','NARFile'),('narSpanScratch3603','narSpan'),('narIndexNodeScratch3603','narIndexNode'),('narFrameScratch3603','narFrame'),('OpenNARScratch3603','OpenNAR'),('narBadScratch3603','narBad'),('narParserScratch3603','narMetadataParser')]
for x,y in pairs:opt=re.sub(r'\b'+x+r'\b',y,opt)
wrapper=next(line for line in raw.splitlines()if line.startswith('func(s *Store)VolumeOpenNAR'))
opt=opt.replace('func(v *NARView)Close()',wrapper+'\nfunc(v *NARView)Close()',1)
stock=re.sub(r'^func\(s \*Store\)VolumeOpenNAR.*\n','',raw,flags=re.M)
for x,y in [('NARView','NARViewStock3605'),('NARNode','NARNodeStock3605'),('NARFile','NARFileStock3605'),('narSpan','narSpanStock3605'),('narIndexNode','narIndexNodeStock3605'),('narFrame','narFrameStock3605'),('OpenNAR','OpenNARStock3605'),('narBad','narBadStock3605')]:stock=re.sub(r'\b'+x+r'\b',y,stock)
p.joinpath('stock_oracle_test.go').write_bytes(subprocess.check_output([gofmt],input=('package main\nimport("bytes";"cmp";"encoding/binary";"fmt";"io";"math";"os";"strings")\n'+stock).encode()))
s=subprocess.check_output([gofmt],input=(old[:a]+opt).encode()).decode()
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
