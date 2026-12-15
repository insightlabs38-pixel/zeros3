from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func buildPruneFrames(');j=s.index('// ApplyHistoryPrune',i)
v=s[i:j]
p='func buildPruneFrames(vs []historyPruneVersion, target int) ([][]byte, error) {\n\tvar frames [][]byte'
assert v.count(p)==1
v=v.replace(p,'func ma3616EmitPruneFrames(vs []historyPruneVersion, target int, emit func([]byte)error) error {',1)
v=v.replace('frames = append(frames, b)','if err := emit(b); err != nil {return err}',1)
assert v.count('return nil, err')==2 and v.count('return frames, nil')==1
v=v.replace('return nil, err','return err').replace('return frames, nil','return nil')
b.write_text(s[:j]+v+s[j:])
