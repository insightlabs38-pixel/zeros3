from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
old="repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: target, Max: 64 << 10}, Limits: lim}"
assert s.count(old)==1
s=s.replace(old,"repSSOptions{Form: repSSFormUKV, Cutter: &repSSHashCutter{Target: target, Max: 64 << 10}, Limits: lim, NoPredict:ma886NoPredict.Load()}",1)
sig="func (b *repBuilder) encodeStructured("
assert s.count(sig)==1
s=s.replace(sig,"var ma886NoPredict atomic.Bool\n\n"+sig,1)
Path("ma886/src/zeros3.go").write_text(s)
