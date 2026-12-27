from pathlib import Path
d=Path(__file__).parent
s=Path('/tmp/zs-resume/studies/2221/final/zeros3.go').read_text()
a=s.index('func repIRStoredOnlyRange(');b=s.index('// Port source:',a)
p=s[a:b]
p=p.replace('if len(sk.Units) != 0 || len(ix.UnitBits) != 0 {\n\t\treturn nil, false, nil\n\t}', 'mixed:=len(sk.Units)!=0||len(ix.UnitBits)!=0')
p=p.replace('for i, m := range sk.Blocks {','''for i, m := range sk.Blocks {
  if mixed&&m.Kind!=repDFStored{stored=i;break}
''',1)
p=p.replace('if stored == 0 || len(suffix) == 0 && sk.TailPadLen != 0 || end != int64(sk.StreamLen) {\n\t\treturn nil, false, nil\n\t}', '''if mixed{
  // No earlier coded bits: first indexed token must lie after the
  // computed stored prefix. Cross-seam and later ranges use incumbent.
  if stored==0||b>end||end>int64(sk.StreamLen)||len(sk.Units)==0||len(ix.UnitBits)==0||ix.UnitBits[0]<8*end{return nil,false,nil}
 }else if stored==0||len(suffix)==0&&sk.TailPadLen!=0||end!=int64(sk.StreamLen){return nil,false,nil}''')
assert 'mixed&&m.Kind' in p
s=s[:a]+p+s[b:]
(d/'modified.go').write_text(s)
# Stock mixed oracle exact accepted 2221, retains prior pure optimization
base=Path('/tmp/zs-resume/studies/2221/final/zeros3.go').read_text()
a=base.index('func repIRMaterializeRange(');b=base.index('\n// Port source: zeros3-z3/ir/rc.go',a)
old=base[a:b].replace('func repIRMaterializeRange(', 'func stockMixedRange2244(')
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"fmt";"sort")\n'+old)
