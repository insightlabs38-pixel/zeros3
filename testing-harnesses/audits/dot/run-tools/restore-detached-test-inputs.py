from pathlib import Path
import shutil
import sys

out=Path(sys.argv[1])
out.mkdir(exist_ok=True,parents=True)
for src,dst in (
    ("ma3262/src/audit_reach_inputs_test.go","audit_reach_inputs_test.go"),
    ("ma3238/ma3238_test.go","audit_shared_root_lifecycle_test.go"),
):
    shutil.copyfile(src,out/dst)
s=Path("ma3267/ma3267_test.go").read_text()
for old,new in (
    ("MA3267","MA3278"),
    ("ma3267Sink","ma3278Sink"),
    ("ma3267PartRoots","ma3278Detach"),
):
    s=s.replace(old,new)
(out/"audit_capture_density_test.go").write_text(s)
s=Path("ma3247/ma3247_test.go").read_text()
a=s.index("func TestMA3247")
b=s.index("func BenchmarkMA3247",a)
s='package main\n\nimport "fmt"\nimport "reflect"\nimport "sort"\nimport "strings"\nimport "testing"\n\n'+s[a:b]
s=s.replace("MA3247","MA3278").replace("ma3247Scratch","ma3278Detach")
s=s.replace("\tma3240Fast.Store(true)\n\tdefer ma3240Fast.Store(false)\n","")
(out/"audit_capture_sort_test.go").write_text(s)
s=Path("ma3268/ma3268_test.go").read_text()
k="func TestMA3268CleanObservedRun(t *testing.T) {"
assert s.count(k)==1
s=s.replace(k,k+"\n\tma3278Detach.Store(true)\n\tdefer ma3278Detach.Store(false)")
(out/"audit_capture_observed_test.go").write_text(s)
