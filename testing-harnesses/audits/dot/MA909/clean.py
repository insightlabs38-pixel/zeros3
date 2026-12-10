from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
a=s.index('func buildCARIndex(');b=s.index('\nconst (',a)
orig=s[a:b]
assert orig.count('rs := append([]carIndexRec(nil), recs...)')==1
ref=orig.replace('func buildCARIndex(', 'func ma909Oracle(',1)
(p/'source/ma909_oracle_test.go').write_text('package main\nimport ("bytes";"encoding/binary";"sort")\n'+ref)
s=s[:a]+'''func buildCARIndex(codec uint64, recs []carIndexRec) []byte {
 return buildOwnedCARIndex(codec, append([]carIndexRec(nil), recs...))
}

// buildOwnedCARIndex may reorder the caller's private records.
func buildOwnedCARIndex(codec uint64, rs []carIndexRec) []byte {
'''+orig.split('rs := append([]carIndexRec(nil), recs...)\n',1)[1]+s[b:]
a=s.index('func buildOwnedCARIndex(');b=s.index('\nconst (',a)
f=s[a:b]
for old,new in [('sort.SliceStable(rs, func(i, j int) bool {\n\t\ta, b := rs[i], rs[j]', 'slices.SortFunc(rs, func(a,b carIndexRec) int {'),('return a.mh < b.mh','return cmp.Compare(a.mh,b.mh)'),('return len(a.digest) < len(b.digest)','return cmp.Compare(len(a.digest),len(b.digest))'),('return c < 0','return c'),('return a.offset < b.offset','return cmp.Compare(a.offset,b.offset)'),('out := binary.AppendUvarint(nil, codec)', '''// The width-group count precedes all rows; subsequent integers have fixed widths.
 size := 4 + len(binary.AppendUvarint(nil, codec))
 for i, r := range rs {
  newHash := codec != carIdxSorted && (i == 0 || rs[i-1].mh != r.mh)
  if newHash { size += 8 + 4 }
  if i == 0 || newHash || len(rs[i-1].digest) != len(r.digest) { size += 4 + 8 }
  size += len(r.digest) + 8
 }
 out := binary.AppendUvarint(make([]byte, 0, size), codec)''')]:
 assert f.count(old)==1,old
 f=f.replace(old,new,1)
s=s[:a]+f+s[b:]
old='return buildCARIndex(rep.indexCodec, recs)'
assert s.count(old)==1
s=s.replace(old,'return buildOwnedCARIndex(rep.indexCodec, recs)')
if '\n\t"cmp"\n' not in s:s=s.replace('\nimport (','\nimport (\n "cmp"',1)
(p/'source/zeros3.go').write_text(s)
