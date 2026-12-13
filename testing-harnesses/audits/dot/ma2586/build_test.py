from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace("TestMA2584BoundedAuthorityTransfer","TestMA2586AuthorityLeaderPilot").replace("ma2584","ma2586").replace("MA2584","MA2586")
s=s.replace("for rep := range 2 {","for rep := range 3 {")
s=s.replace("workers := 1 << ((q + rep) % 3)",'''mode := [...]string{"serial", "naive", "leader"}[(q+rep)%3]
				workers := 4
				if mode=="serial"{workers=1}''')
a=s.index("\t\t\t\terr := forEachBounded(n, workers,")
b=s.index("\n\t\t\t\telapsed := time.Since(start)",a)
s=s[:a]+'''				replicate := func(i int) {
					p := cfg
					p.Dest.Key = fmt.Sprintf("k%03d", i)
					stats[i], errs[i] = replicateObject(p)
				}
				first := 0
				if mode=="leader" {
					replicate(0)
					mustOK(t,errs[0])
					if stats[0].AuthorityBytes<=0 {t.Fatal("first exact duplicate did not import the known authority closure")}
					first=1
				}
				err := forEachBounded(n-first, workers, func(i int) error {
					replicate(i+first)
					return nil
				})'''+s[b:]
s=s.replace("rtt_ms=%d rep=%d workers=%d","rtt_ms=%d rep=%d mode=%s workers=%d").replace("delay.Milliseconds(), rep, workers, n,","delay.Milliseconds(), rep, mode, workers, n,")
Path(sys.argv[2]).write_text(s)
