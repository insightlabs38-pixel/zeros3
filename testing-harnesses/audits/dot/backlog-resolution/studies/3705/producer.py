import pathlib,sys
p=pathlib.Path(__file__).parent
s=(p.parent/'3703/reference.py').read_text()
s=s.replace("from inverse import stream","from inverse import stream\nfixture=base/'zs-xz-chain3705';fixture.mkdir(exist_ok=True)",1)
s=s.replace('  original=stage','  original=stage\n  (fixture/(name+".raw")).write_bytes(raw)\n  (fixture/(name+"-"+str(len(rows))+".filtered")).write_bytes(original)',1)
exec(compile(s,str(p.parent/'3703/reference.py'),'exec'))
