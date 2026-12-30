# Existing independent physical and exact decoded reference parsers, new actual producer manifest only.
import pathlib,sys
n=int(sys.argv.pop(1));assert n in (4268,4271)
s=pathlib.Path(f'studies/{n}/reference.py').read_text()
assert 'studies/4188/out/result.json' in s
s=s.replace('studies/4188/out/result.json','studies/4369/out/result.json')
exec(compile(s,f'<{n} unchanged reference, crossed geometry>','exec'))
