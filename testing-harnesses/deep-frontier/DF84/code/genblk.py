# genblk.py OUTDIR NAME SIZE_MIB VERSIONS BLOCKS SEED POOLFILE: stress family (F29 u-blk analogue): an image of
# pooled 4 KiB blocks of real content; each version rewrites BLOCKS random blocks in place.
import sys, random, os
out, name, mib, nv, nb, seed, pool = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]), int(sys.argv[5]), int(sys.argv[6]), sys.argv[7]
r = random.Random(seed)
p = open(pool, 'rb').read()
npool = len(p) // 4096
size = mib << 20
img = bytearray()
while len(img) < size:
    i = r.randrange(npool); img += p[i*4096:(i+1)*4096]
img = img[:size]
os.makedirs(out, exist_ok=True)
rows = []
for v in range(nv):
    if v:
        for _ in range(nb):
            b = r.randrange(size // 4096); i = r.randrange(npool)
            img[b*4096:(b+1)*4096] = p[i*4096:(i+1)*4096]
    f = f"{out}/{name}-{v}.img"; open(f, 'wb').write(img); rows.append(f"img/{name}\t{f}")
open(f"/home/user/fx/mf/{name}.tsv", 'w').write("\n".join(rows) + "\n")
