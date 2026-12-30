import pathlib,sys,json
s=pathlib.Path('studies/4753/reference.py').read_text();g={};exec(s[:s.index('\nout=run')],g);out=g['run'](pathlib.Path(sys.argv[1]),json.load(open('studies/4756/out/source.json')),False);print(json.dumps(out,separators=(',',':')))
