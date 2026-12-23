import json,sys
# steps.py OUT.jsonl: every step of every run
for l in open(sys.argv[1]):
    r=json.loads(l)
    if 'passes' in r: print(r['arm'],r['fam'],r['step'],*(f"{k}={r[k]/1e3:.0f}K" if r[k]>9999 else f"{k}={r[k]:.4g}" for k in('packs','npacks','cache','cpu','wrote','merged','pw','passes','rchar','probe')))
