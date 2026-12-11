from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'recovery-df7172/src/zeros3.go').read_text()
a='data := coverPackDict(sample(train, smallContextSample), smallContextBytes)'
assert t.count(a)==1
t=t.replace(a, '''trainRows := sample(train, smallContextSample)
    data := ma1447TrainHook(trainRows, smallContextBytes)''')
t=t.replace('func chooseSmallRecordContext(', 'var ma1447TrainHook = coverPackDict\n\nfunc chooseSmallRecordContext(',1)
(p/'src/zeros3.go').write_text(t)
h=(p.parent/'lr498/src/lr498_cover_test.go').read_text()
(p/'src/lr498_cover_test.go').write_text(h)
