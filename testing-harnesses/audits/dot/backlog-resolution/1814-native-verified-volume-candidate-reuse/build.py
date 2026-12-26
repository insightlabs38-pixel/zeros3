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
