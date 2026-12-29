import pathlib,sys
p=pathlib.Path(__file__).parent;s=pathlib.Path(sys.argv[1]).read_text();a=s.index('func lzrcDecode(');b=s.index('// rcLit decodes',a);s=s[a:b]
s=s.replace('func lzrcDecode(win []byte, start int, src []byte, m *lzrcModel)','func backlogLZRCWindow3522(win []byte, start int, src []byte, m *lzrcModel, dict int)',1)
# Record every explicit history access. The general stock core is not modified.
s=s.replace('if state >= 7 {','if state >= 7 {\n if int(reps[0])>pos||int(reps[0])>dict{return errLZRC}',1)
s=s.replace('if dist > pos || int(n) > end-pos {','if dist > pos || dist > dict || int(n) > end-pos {',1)
# Short-repeat arm uses its own distance check in the stock decoder.
s=s.replace('if int(reps[0]) > pos {','if int(reps[0]) > pos || int(reps[0]) > dict {')
s=s.replace('if dist > pos {','if dist > pos || dist > dict {')
p.joinpath('bounded_oracle_test.go').write_text('package main\nimport("encoding/binary")\n'+s)
