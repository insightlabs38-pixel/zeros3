from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func (s *Store) VolumeChanges(')
b=s.index('// VolumeVerifiedRanges',a)
f=s[a:b]
m=f.index('\t// Candidates: block ranges')
n=f.index('\n\temit := func',m)
prefix=f[:m]
# Keep old public wrapper, argument order, equality and native reader lifetimes.
prefix=prefix.replace('geo, end := b.root.geo, max(a.root.Size, b.root.Size)','geo := b.root.geo')
prefix+='''	cand,err:=s.volumeChangeCandidates(a,b)
	if err!=nil {return nil,0,err}
	return s.volumeChangePage(a,b,cand,off,limit)
}

// volumeChangeCandidates derives the immutable conservative ranges once.
func (s *Store) volumeChangeCandidates(a,b *VolumeReader)([]VolumeRange,error) {
	if a.root.commit==b.root.commit {return nil,nil}
	geo:=b.root.geo
'''
cand=f[m:n].replace('return nil, 0, err','return nil, err')
cand+='''
	return cand,nil
}

// volumeChangePage visits a pinned pair using a previously derived candidate
// union. The public pagination path still opens and checks each request.
func (s *Store) volumeChangePage(a,b *VolumeReader,cand []VolumeRange, off int64,limit int)(out []VolumeRange,next int64,err error) {
	out=[]VolumeRange{}
	geo,end:=b.root.geo,max(a.root.Size,b.root.Size)
'''
rest=f[n:]
s=s[:a]+prefix+cand+rest+s[b:]
a=s.index('func (s *Store) VolumeVerifiedChanges(')
b=s.index('// volRowsDiffer',a)
f=s[a:b]
old=f.replace('VolumeVerifiedChanges(', 'stockVolumeVerifiedChanges1814(')
# Rewrite only the page retrieval and candidate initialization; body/extent
# classification and cursor semantics stay byte-identical.
p='''	var cursor int64
	last := int64(-1)
	for {
		page, next, e := s.VolumeChanges(vol, a.root.Gen, b.root.Gen, cursor, 1024)'''
q='''	cand,e:=s.volumeChangeCandidates(a,b)
	if e!=nil {return res,e}
	var cursor int64
	last := int64(-1)
	for {
		page, next, e := s.volumeChangePage(a,b,cand,cursor,1024)'''
assert f.count(p)==1
s=s[:a]+f.replace(p,q)+s[b:]
Path(sys.argv[2]).write_text(s)
Path(__file__).with_name('stock_oracle_test.go').write_text('package main\nimport("bytes";"context";"encoding/hex";"fmt";"io")\n'+old)

# Format with the pinned Go toolchain after constructor execution.
import subprocess
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
# The previous study established candidate union reuse alone does not remove
# repeated row-window reconstruction. Use one shared walker instead.
s=Path(sys.argv[2]).read_text()
a=s.index('func (s *Store) volumeChangePage(')
b=s.index('// VolumeVerifiedRanges',a)
f=s[a:b]
m=f.index('\tconst window = 1 << 14')
n=f.rindex('\treturn page()')
loop=f[m:n]
loop=loop.replace('if limit > 0 && len(out) > limit {\n\t\t\t\treturn page()\n\t\t\t}', 'if stop!=nil&&stop(){return nil}')
loop=loop.replace('return nil, 0, err','return err')
assert 'limit > 0' not in loop and 'return page()' not in loop
f=f[:m]+'''	if err:=s.volumeChangeWalk(a,b,cand,off,func()bool{return limit>0&&len(out)>limit},emit);err!=nil{return nil,0,err}
	return page()
}

// volumeChangeWalk visits each existing sorted conservative range once.
// The ordinary page path retains its previous stop boundary and behavior.
func (s *Store) volumeChangeWalk(a,b *VolumeReader,cand []VolumeRange,off int64,stop func()bool,emit func(uint64,uint64))error {
	geo,end:=b.root.geo,max(a.root.Size,b.root.Size)
'''+loop+'''	return nil
}

// volumeChangeVisit emits a single exact, coalesced conservative mapping
// stream. Size-tail presence covers every candidate above the smaller size.
func (s *Store) volumeChangeVisit(a,b *VolumeReader,ctx context.Context,consume func(VolumeRange)error)error {
	cand,e:=s.volumeChangeCandidates(a,b)
	if e!=nil{return e}
	geo:=a.root.geo
	common,end:=min(a.root.Size,b.root.Size),max(a.root.Size,b.root.Size)
	var pending VolumeRange
	push:=func(lo,hi int64)error {
		if lo>=hi{return nil}
		if pending.Len>0&&lo<=pending.Off+pending.Len {
			pending.Len=max(pending.Len,hi-pending.Off)
			return nil
		}
		if pending.Len>0 {if err:=consume(pending);err!=nil{return err}}
		pending=VolumeRange{lo,hi-lo}
		return nil
	}
	var cause error
	if e=s.volumeChangeWalk(a,b,cand,0,func()bool{
		if cause==nil {cause=ctx.Err()}
		return cause!=nil
	},func(lo,hi uint64){
		if cause==nil{cause=push(int64(lo)<<geo.blockLog,min(int64(hi)<<geo.blockLog,common))}
	});e!=nil{return e}
	if cause!=nil{return cause}
	if e=push(common,end);e!=nil{return e}
	if pending.Len>0{return consume(pending)}
	return nil
}

'''
s=s[:a]+f+s[b:]
a=s.index('func (s *Store) VolumeVerifiedChanges(')
b=s.index('// volRowsDiffer',a)
f=s[a:b]
m=f.index('\tcand, e := s.volumeChangeCandidates(a, b)')
n=f.index('\tdata.flush()',m)
old=f[m:n]
start=old.index('\t\tfor _, r := range page {')+len('\t\tfor _, r := range page {\n')
end=old.index('\n\t\tif next == 0 {')
body=old[start:end]
# Strip the page slice loop's close, keep per-block iteration.
assert body.endswith('\n\t\t}')
body=body[:-len('\n\t\t}')]
body=body.replace('return res, e','return e')
new='''	last:=int64(-1)
	if e=s.volumeChangeVisit(a,b,ctx,func(r VolumeRange)error {
'''+body+'''
		return nil
	});e!=nil{return res,e}
'''
s=s[:a]+f[:m]+new+f[n:]+s[b:]
Path(sys.argv[2]).write_text(s)
subprocess.run(["gofmt","-w",sys.argv[2]],check=True)
