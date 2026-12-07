"""survive.py A.trace B.trace: fate of every record of A that is still present in B (DF47 phase A).
Classes: untouched (same pack file, same bytes), moved-identical (new pack, identical payload: copied or
re-encoded to the same bytes), recoded (new pack, different payload). Bytes are stored bytes in A."""
import sys, collections
def load(p):
    packs, recs = {}, collections.defaultdict(list)
    for ln in open(p):
        f = ln.rstrip("\n").split("\t")
        if f[0] == "P": packs[f[1]] = f[2]
        elif f[0] == "R": recs[f[3]].append((f[1], int(f[4]), int(f[5]), int(f[6]), f[7], f[8]))
    return packs, recs
pa, ra = load(sys.argv[1]); pb, rb = load(sys.argv[2])
st = collections.Counter(); n = collections.Counter(); bycodec = collections.Counter()
for sha, la in ra.items():
    if sha not in rb: st["dead"] += la[0][3]; n["dead"] += 1; continue
    a, b = la[0], rb[sha][0]
    if pa.get(a[0]) and pa.get(a[0]) == pb.get(a[0]) : k = "untouched"
    elif any(x[5] == a[5] for x in rb[sha]): k = "moved-identical"
    else: k = "recoded"
    st[k] += a[3]; n[k] += 1; bycodec[(k, a[1], b[1])] += a[3]
tot = sum(v for k, v in st.items() if k != "dead")
print("class\trecords\tstored_bytes\tshare_of_live")
for k in ("untouched", "moved-identical", "recoded", "dead"):
    print(f"{k}\t{n[k]}\t{st[k]}\t{st[k]/tot if tot and k!='dead' else 0:.3f}")
print("by (class, codec_a, codec_b): stored bytes")
for (k, ca, cb), v in sorted(bycodec.items(), key=lambda x: -x[1])[:10]: print(f"  {k}\t{ca}->{cb}\t{v}")
