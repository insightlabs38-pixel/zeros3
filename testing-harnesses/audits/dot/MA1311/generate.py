from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1308/src/zeros3.go').read_text()
i=s.index('func buildPruneFrames(');j=s.index('// ApplyHistoryPrune durably',i)
g=s[i:j]
a='func buildPruneFrames(vs []historyPruneVersion, target int) ([][]byte, error) {'
assert g.count(a)==1
g=g.replace(a,'func ma1311Visit(vs []historyPruneVersion,target int,consume func([]byte)error)error{')
g=g.replace('\tvar frames [][]byte\n','').replace('return nil, e','return e')
g=g.replace('frames = append(frames, b)','if e:=consume(b);e!=nil{return e}').replace('return frames, nil','return nil')
assert 'frames = append' not in g and 'consume(b)' in g
t=(p/'fixture.go.txt').read_text().replace('// INSERT VISITOR',g)
(p/'src/ma1311_test.go').write_text(t)
