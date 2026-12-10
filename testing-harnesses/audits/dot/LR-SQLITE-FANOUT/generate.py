from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
a=s.index('func sqliteEncode(');b=s.index('// sqliteRecipe is a parsed',a);r=s[a:b]
assert r.count('sqliteFanout')==2
r=r.replace('head = binary.AppendUvarint(head, sqliteFanout)','fan:=lrSQLiteFan.Load();if fan<2||fan>sqliteMaxFanout{fan=sqliteFanout}\n head=binary.AppendUvarint(head,uint64(fan))')
r=r.replace('(i+1)%sqliteFanout','(i+1)%fan')
(p/'src'/'zeros3.go').write_text(s[:a]+r+s[b:])
