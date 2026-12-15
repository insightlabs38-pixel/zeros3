from pathlib import Path
s=Path('ma3470/ma3470_test.go').read_text()
s=s[:s.index('func TestMA3470PricingCodecState')]
s=s.replace('TestMA3470WholePricingReuse','TestMA3476PricingTriple')
s=s.replace('"runtime"','"runtime"\n "runtime/debug"')
s=s.replace('maxPaths, rounds := 24, 4\n\tif os.Getenv("MA3470_RACE") == "1" {\n\t\tmaxPaths, rounds = 12, 2\n\t}', 'const maxPaths, rounds = 24, 6')
s=s.replace('for r := 0; r < rounds; r++ {\n\t\t\t\tfor _, arm := range []int{r % 2, 1 - r%2} {\n\t\t\t\t\tma3470ReusePricing.Store(arm != 0)', '''old := debug.SetMemoryLimit(-1)
            defer debug.SetMemoryLimit(old)
            // Balance each position exactly twice, including an independent stock A/A.
            order:=[][3]int{{0,1,2},{1,2,0},{2,1,0},{0,2,1},{1,0,2},{2,0,1}}
            for _,limit:=range []int64{old, 96<<20} {
            debug.SetMemoryLimit(limit)
            for r := 0; r < rounds; r++ {
                for _, arm := range order[r] {
                    ma3470ReusePricing.Store(arm == 2)''')
s=s.replace('t.Logf("MA3470 price cmake=%t objects=%d round=%d mode=%d ns=%d cpuNS=%d bytes=%d queries=%d broad=%d constructors=%d", cmake, len(keys), r, arm, ns, cpu, b.TotalAlloc-a.TotalAlloc, ma3461Queries.Load(), ma3461Broad.Load(), ma3470Constructions.Load())','''t.Logf("MA3476 price cmake=%t objects=%d limit=%d round=%d mode=%d ns=%d cpuNS=%d bytes=%d gc=%d pause=%d queries=%d broad=%d constructors=%d", cmake, len(keys), limit, r, arm, ns, cpu, b.TotalAlloc-a.TotalAlloc,b.NumGC-a.NumGC,b.PauseTotalNs-a.PauseTotalNs, ma3461Queries.Load(), ma3461Broad.Load(), ma3470Constructions.Load())''')
s=s.replace('\n\t\t\tcreds :=', '\n            }\n\t\t\tcreds :=')
s=s.replace('MA3470 exact:', 'MA3476 exact:')
assert 'arm == 2' in s and '\t"runtime/debug"' not in s and '96<<20' in s
Path('ma3476/ma3476_test.go').write_text(s)
