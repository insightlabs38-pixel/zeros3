import pathlib,sys,textwrap
p=pathlib.Path(__file__).parent
s=(p.parent/'3700/producer.py').read_text()
s=s.replace('from inverse import stream','sys.path.insert(0,str(pathlib.Path(__file__).parent.parent/"3700"))\nfrom inverse import stream\nfixture=base/"zs-bcj-fixtures3701";fixture.mkdir(exist_ok=True)')
needle='    for step in (1,3,7,63,4096,65537):'
s=s.replace(needle,'''    stem=fixture/f"{arch}-{off}-{tail}"
    stem.with_suffix(".raw").write_bytes(original)
    stem.with_suffix(".filtered").write_bytes(altered)
'''+needle)
exec(compile(s,str(p.parent/'3700/producer.py'),'exec'))
