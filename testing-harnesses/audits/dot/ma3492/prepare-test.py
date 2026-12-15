from pathlib import Path
s=Path('ma3476/ma3476_test.go').read_text()
raw=Path('ma3481/ma3481_test.go').read_text()
s=s.replace('TestMA3476PricingTriple','TestMA3492PricePathFourArms').replace('MA3476','MA3492')
s=s.replace('defer ma3470ReusePricing.Store(false)','defer ma3492Reuse.Store(false)\n defer ma3481PriceOnly.Store(false)')
start=s.index('\t\t\t// Balance each position')
end=s.index('\n\t\t\tfor _, limit',start)
s=s[:start]+'''			// Williams design: each mode occupies each position once per block.
			order := [][4]int{{0,1,3,2},{1,2,0,3},{2,3,1,0},{3,0,2,1},{1,0,2,3},{2,1,3,0},{3,2,0,1},{0,3,1,2}}'''+s[end:]
s=s.replace('const maxPaths, rounds = 24, 6','const maxPaths, rounds = 24, 8')
s=s.replace('ma3470ReusePricing.Store(false)','ma3492Reuse.Store(false)\n ma3481PriceOnly.Store(false)').replace('ma3470ReusePricing.Store(arm == 2)','ma3492Reuse.Store(arm == 2)\n ma3481PriceOnly.Store(arm == 3)').replace('ma3470Constructions','ma3481Constructions')
s+='\n'+raw[raw.index('func TestMA3481RawPricingCost'):].replace('MA3481','MA3492')
Path('ma3492/ma3492_test.go').write_text(s)
