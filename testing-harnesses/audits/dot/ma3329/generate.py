from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:])
subprocess.run([sys.executable,str(Path(__file__).resolve().parent.parent/"ma3322/generate.py"),str(a),str(b)],check=True)
s=b.read_text()
stock=a.read_text()
i=s.index("func (s *Store) applyHistoryPrune(");j=s.index("\n// nsPublishNow",i)
old=stock[stock.index("func (s *Store) applyHistoryPrune("):stock.index("\n// nsPublishNow",stock.index("func (s *Store) applyHistoryPrune("))]
assert old.count("func (s *Store) applyHistoryPrune(")==1
old=old.replace("func (s *Store) applyHistoryPrune(","func (s *Store) ma3329StockPrune(")
q='\n\tdefer s.purgeServingCaches()'
v=s[i:j]
assert v.count(q)==1
v=v.replace(q,'''
    mode:=ma3329Mode.Load()
    if mode==0{return s.ma3329StockPrune(res,frameTarget)}'''+q)
q='defer func() { // whether or not every frame applied: forgetting only makes the next mark read more\n'
assert v.count(q)==1
v=v.replace(q,q+'''        if mode==2&&s.markMemo.Load()==nil{return}
''')
s=s[:i]+v+"\n"+old+s[j:]+"\nvar ma3329Mode atomic.Int32\n"
b.write_text(s)
