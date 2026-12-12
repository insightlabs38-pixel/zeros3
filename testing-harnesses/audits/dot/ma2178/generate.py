from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (g *rgGraph) cdcOpt(');b=s.index('\nfunc ',a+10);q=s[a:b]
old='''switch {
				case data != nil && off+p.Len <= int64(len(data)):
					phys = packPriceLen(data[off:off+p.Len]) + packRecordBytes
				case len(o.pieces) < len(prices) && prices[len(o.pieces)] >= 0:''';
assert q.count(old)==1
q=q.replace(old,'''havePrice:=len(o.pieces)<len(prices) && prices[len(o.pieces)]>=0
                switch {
                case ma2178Mode.Load()!=0 && havePrice:
                    ma2178Reused.Add(1)
                    phys=prices[len(o.pieces)]
				case data != nil && off+p.Len <= int64(len(data)):
                    ma2178Direct.Add(1)
					phys = packPriceLen(data[off:off+p.Len]) + packRecordBytes
				case havePrice:''')
s=s[:a]+q+s[b:]
a=s.index('func (g *rgGraph) generate(');b=s.index('// compiledOpts supplements',a);q=s[a:b]
old='fe.prices = g.chunkPrices(nd, data)'
assert q.count(old)==1
q=q.replace(old,old+'\n                    if ma2178Mode.Load()!=0 {prices=fe.prices}')
s=s[:a]+q+s[b:]
a=s.index('func (g *rgGraph) chunkPrices(');b=s.index('func setBytes(',a);q=s[a:b]
old='out[k] = packPriceLen(data[off:off+c.Length]) + packRecordBytes'
assert q.count(old)==1
q=q.replace(old,'ma2178Feature.Add(1)\n                '+old)
p.write_text(s[:a]+q+s[b:]+'\nvar ma2178Mode atomic.Int32\nvar ma2178Reused,ma2178Feature,ma2178Direct atomic.Int64\n')
