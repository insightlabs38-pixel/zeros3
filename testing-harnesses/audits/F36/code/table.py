#!/usr/bin/env python3
import sys
sys.path.insert(0, '/home/user/lab/code')
import cost
runs, _ = cost.load(sys.argv[1:])
for k in sorted(runs, key=str):
    st = runs[k]; sm = cost.summary(st)
    c = {n: cost.price(st, P)['total'] * 1e3 for n, P in cost.PRICES.items()}
    mb = [o for o in st[-1]['Objs'] if o['M'] > 1]
    print(f"{k[1]:9} {k[3]:7} s{k[2]} GBw={sm['GBweeks']:.3f} final={sm['final']/1e6:6.1f}MB live={sm['finalLive']/sm['final']:.2f} getMB={sm['GetBytes']/1e6:5.0f} clean={sm['CleanedObjects']:3} objs={sm['objs']:3} bundles={len(mb)}",
          ' '.join(f"{n[:8]}={v:.2f}" for n, v in c.items()))
