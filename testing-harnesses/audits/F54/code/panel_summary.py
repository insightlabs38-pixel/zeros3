# Summarise a record panel TSV: stored bytes per logical byte for pin and candidate, encode and decode time per record.
import csv, sys, collections, statistics as S
rows = list(csv.DictReader(open(sys.argv[1]), delimiter='\t'))
g = collections.defaultdict(list)
for r in rows: g[r['file']].append(r)
print(f"{'file':44s} {'logical':>10s} {'pin':>6s} {'cand':>6s} {'chg':>6s} {'rowrec':>6s} {'pin_enc_ms':>10s} {'cand_enc_ms':>11s} {'dec_ms':>7s} {'price/pin':>9s} {'price/cand':>10s}")
T = collections.Counter()
for f, rs in sorted(g.items()):
    L = sum(int(r['len']) for r in rs); P = sum(int(r['pin']) for r in rs); C = sum(int(r['cand']) for r in rs)
    nrow = sum(1 for r in rs if r['cand_codec'] == '15')
    pe = sum(int(r['pin_enc_us']) for r in rs) / 1e3; ce = sum(int(r['cand_enc_us']) for r in rs) / 1e3
    dec = [int(r['dec_us']) / 1e3 for r in rs if r['cand_codec'] == '15']
    pp = sum(int(r['pin_price']) for r in rs) / P; cp = sum(int(r['cand_price']) for r in rs) / max(1, C)
    print(f"{f[:44]:44s} {L:10d} {P/L:6.3f} {C/L:6.3f} {C/P-1:+6.1%} {nrow:3d}/{len(rs):<3d} {pe/len(rs):10.2f} {ce/len(rs):11.2f} {S.median(dec) if dec else 0:7.3f} {pp:9.2f} {cp:10.2f}")
    T['L'] += L; T['P'] += P; T['C'] += C; T['pe'] += pe; T['ce'] += ce
print(f"{'total':44s} {T['L']:10d} {T['P']/T['L']:6.3f} {T['C']/T['L']:6.3f} {T['C']/T['P']-1:+6.1%}  encode s pin {T['pe']/1e3:.2f} cand {T['ce']/1e3:.2f}")
