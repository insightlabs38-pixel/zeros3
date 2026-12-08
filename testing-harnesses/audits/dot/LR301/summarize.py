import pathlib,re,sys
print('pin\tfamily\twidth\twindow\tlogical\tchunks\tunique\tpaid\tpaid_to_canonical\tcpu_ns\tcpu_to_canonical')
for p in sorted(pathlib.Path(sys.argv[1]).glob('pin-*.log')):
 t=p.read_text()
 assert t.count('\nPASS\n')==1
 rows=[dict(re.findall(r'(\w+)=(\w+)',l)) for l in t.splitlines() if 'LR301 family=' in l]
 assert len(rows)==12
 for f in ('curl','nginx','jq'):
  chosen=[r for r in rows if r['family']==f]
  base=next(r for r in chosen if r['width']=='0')
  for r in chosen:
   d,c=int(r['paid'])/int(base['paid']),int(r['medianScanCPU'])/int(base['medianScanCPU'])
   print(f'{p.stem}\t{f}\t{r["width"]}\t{r["window"]}\t{r["logical"]}\t{r["chunks"]}\t{r["unique"]}\t{r["paid"]}\t{d:.6f}\t{r["medianScanCPU"]}\t{c:.4f}')
