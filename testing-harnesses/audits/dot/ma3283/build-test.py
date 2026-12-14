from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA3277","MA3283").replace("ma3277","ma3283")
# Compare stock, full arena, adaptive arena, duplicate stock.
s=s.replace("""for _, v := range []bool{false, true} {
					got := ma3283Order(jobs, ma3283Key, v)
					if len(got) != n || !slices.Equal(want, got) {
						t.Fatalf("n=%d seed=%d shape=%s selective=%v", n, seed, shape, v)
					}
					count++
				}""","""got:=ma3283Order(jobs,ma3283Key)
                if len(got)!=n||!slices.Equal(want,got){
                    t.Fatalf("n=%d seed=%d shape=%s",n,seed,shape)
                }
                count++""")
assert "selective=%v" not in s
s=s.replace("ma3283Order(jobs, ma3283Key, arm == 2)","ma3277Order(jobs,ma3283Key,false)\n                            if arm==2{ma3283Keep=ma3283Order(jobs,ma3283Key)}")
# Make arm 2 call only adaptive, not full followed by adaptive.
s=s.replace("ma3283Keep = ma3277Order(jobs,ma3283Key,false)\n                            if arm==2{ma3283Keep=ma3283Order(jobs,ma3283Key)}","if arm==2{ma3283Keep=ma3283Order(jobs,ma3283Key)}else{ma3283Keep=ma3277Order(jobs,ma3283Key,false)}")
assert "ma3283Key, arm" not in s
b.write_text(s)
