from pathlib import Path
s=Path('owner243/zeros3.go').read_text();a=s.index('func streamPlain(');b=s.index('// streamJSONSlow',a)
Path('studies/5065/native-extracted.go').write_text('package main\nimport "strings"\n'+s[a:b])
