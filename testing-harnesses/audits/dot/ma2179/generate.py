from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) cdcOpt(');b=s.index('\nfunc ',a+10);q=s[a:b]
old='''case data != nil && off+p.Len <= int64(len(data)):
					phys = packPriceLen(data[off:off+p.Len]) + packRecordBytes
				case len(o.pieces) < len(prices) && prices[len(o.pieces)] >= 0:
					phys = prices[len(o.pieces)] // DF24: the same price, from the plan cache'''
assert q.count(old)==1
q=q.replace(old,'''case len(o.pieces) < len(prices) && prices[len(o.pieces)] >= 0:
                    // The feature pass already priced these exact bytes.
                    phys = prices[len(o.pieces)]
                case data != nil && off+p.Len <= int64(len(data)):
                    phys = packPriceLen(data[off:off+p.Len]) + packRecordBytes''')
s=s[:a]+q+s[b:]
a=s.index('func (g *rgGraph) generate(');b=s.index('// compiledOpts supplements',a);q=s[a:b]
old='fe.prices = g.chunkPrices(nd, data)'
assert q.count(old)==1
q=q.replace(old,'''prices = g.chunkPrices(nd,data)
                    fe.prices = prices''')
p.write_text(s[:a]+q+s[b:])
