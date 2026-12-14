from pathlib import Path
import json,sys
s=Path(sys.argv[1]).read_text()
assert "MA3036 exact repeat import reports=120" in s and "\nPASS\n" in s
d=json.loads(Path(sys.argv[2]).read_text())
q={}
for k,z in sorted(d.items()):
    typed=z["typed"]; both=z["both"]
    q[k]={"typed_cpu":typed["cpu"]["paired"],"placebo_cpu":z["placebo"]["cpu"]["paired"],
          "scratch_vs_typed_cpu":both["cpu"]["paired"]/typed["cpu"]["paired"],
          "scratch_vs_typed_alloc":both["alloc"]["paired"]/typed["alloc"]["paired"]}
typed=all(not(x["typed_cpu"]>1.10 and x["placebo_cpu"]<=1.05) for x in q.values())
scratch=all(x["scratch_vs_typed_cpu"]<=1.05 and x["scratch_vs_typed_alloc"]<=(.98 if k.endswith("/full") else 1.05) for k,x in q.items())
print(json.dumps({"passed":typed,"scratch":typed and scratch,"lanes":q},indent=2))
sys.exit(not typed)
