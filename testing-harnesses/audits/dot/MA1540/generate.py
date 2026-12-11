from pathlib import Path
root=Path(__file__).resolve().parent
p=root.parent/'ma1524'/'generate.py'
code=compile(p.read_text(),str(p),"exec")
exec(code,{"__file__":str(root/'generate.py')})
p=root.parent/'ma1526'/'generate.py'
code=compile(p.read_text(),str(p),"exec")
exec(code,{"__file__":str(root/'generate.py')})
p=root.parent/'ma1534'/'generate.py'
code=compile(p.read_text(),str(p),"exec")
exec(code,{"__file__":str(root/'generate.py')})
