# LR307: raw-hot retains 8–25% actual capacity gains, with material rewrite cost
All 18 native arms preserve exact current, history, first snapshot, and warm-query bytes. Stock selective cold compression produces 9,893 compressed hot rows in curl, 1,021 nginx and 960–961 jq. The experimental seam prevents **all** of those hot compressions on these initially raw seeds; no cold layer proof or compression is weakened and no public CLI option exists.
| Source family | Whole-store saving with raw hot | Share of stock selective saving retained | Warm full p95 vs raw | Warm short-range p95 vs raw |
|---|---:|---:|---:|---:|
| curl | 24.53% | 36.9% | 0.35× / 1.56× | 1.32× / 1.41× |
| nginx | 7.99% | 10.4% | 1.08× / 0.95× | 0.71× / 0.81× |
| jq | 16.58% | 32.1% | 0.79× / 0.89× | 1.34× / 0.98× |
Real replacement writes per byte saved are about 2.70× curl, 11.19× nginx, 3.57× jq; keeping hot raw makes replacement files larger than stock even though current payload stays independently readable. Curl's short-range loss repeats despite no hot compressed rows, and jq is mixed. Only nginx clears the strict warm envelope in all measured cells, so the two-family adoption gate fails. Preserve the exact experiment, no engine/default change. Test the existing published deferral threshold next: fewer physically rewritten hot packs may matter at least as much as output codec. No signed network, cold-disk or upstream generalization.
