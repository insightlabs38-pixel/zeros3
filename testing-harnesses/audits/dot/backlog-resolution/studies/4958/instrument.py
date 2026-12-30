import pathlib,sys
p=pathlib.Path(sys.argv[1]);s=p.read_text()
old='''\tcase repPQCodecLZ4Raw:
        if err := hcBrotliEnsureDict(); err != nil {
            return nil, rec, err
        }
'''.replace('        ','\t\t').replace('            ','\t\t\t')
# literal source avoids whitespace conversion ambiguity
old="\tcase repPQCodecLZ4Raw:\n\t\tif err := hcBrotliEnsureDict(); err != nil {\n\t\t\treturn nil, rec, err\n\t\t}\n"
assert s.count(old)==1
if len(sys.argv)>2 and sys.argv[2]=='candidate':
 p.write_text(s.replace(old,"\tcase repPQCodecLZ4Raw:\n"))
else:
 new="\tcase repPQCodecLZ4Raw:\n\t\tif !lz44958Skip { if err := hcBrotliEnsureDict(); err != nil { return nil, rec, err } }\n"
 p.write_text(s.replace(old,new)+"\nvar lz44958Skip bool\n")
