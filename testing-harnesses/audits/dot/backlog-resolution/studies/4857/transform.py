import pathlib,sys,difflib
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
a=' PostgresScalarInlineBytes\n)';b=' PostgresScalarInlineBytes\n PostgresScalarBits4 // IEEE binary32 or other exact 32-bit physical scalar\n PostgresScalarBits8 // IEEE binary64 or other exact 64-bit physical scalar\n PostgresScalarUUID // 16 original bytes, alignment 1\n)'
assert s.count(a)==1;s=s.replace(a,b)
a='k>PostgresScalarInlineBytes';assert s.count(a)==1;s=s.replace(a,'k>PostgresScalarUUID')
a='case PostgresScalarBool:width=1}';assert s.count(a)==1;s=s.replace(a,'case PostgresScalarBool:width=1;case PostgresScalarBits4:width=4;case PostgresScalarBits8:width=8;case PostgresScalarUUID:width=16}')
a='if width!=0{at=(at+width-1)&^(width-1);';assert s.count(a)==1;s=s.replace(a,'if width!=0{align:=width;if k==PostgresScalarUUID{align=1};at=(at+align-1)&^(align-1);')
a='case PostgresScalarBool:if p[at]>1{return bad("boolean value")};v.Bits=uint64(p[at])}'
assert s.count(a)==1;s=s.replace(a,'case PostgresScalarBool:if p[at]>1{return bad("boolean value")};v.Bits=uint64(p[at]);case PostgresScalarBits4:v.Bits=uint64(o.Uint32(p[at:]));case PostgresScalarBits8:v.Bits=o.Uint64(p[at:]);case PostgresScalarUUID:if selected[i]{v.Bytes=bytes.Clone(p[at:at+16])}}')
pathlib.Path(__file__).with_name('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
