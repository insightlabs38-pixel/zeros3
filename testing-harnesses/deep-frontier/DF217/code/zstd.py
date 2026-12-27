# The zstd writer of section 16zz3 against libzstd (numcodecs, level 0 = libzstd's default 3) on 240 real 256x256 int16
# chunks of GOES-16 C01, and libzstd decoding every frame the writer made. Runs TestDF217LabZstdFrame (build tag df217lab).
import glob, os, subprocess, sys, time, h5py, numpy as np, numcodecs
repo, out = sys.argv[1], os.path.abspath("chunks.bin")
cs = []
for f in sorted(glob.glob("/home/user/lab/data/dev/*.nc"))[:2]:
    x = np.asarray(h5py.File(f)["CMI"][...])
    cs += [np.ascontiguousarray(x[i:i+256, j:j+256]).astype("<i2").tobytes() for i in range(0, 2816, 256) for j in range(0, 4864, 256)]
cs = cs[:240]
open(out, "wb").write(b"".join(cs))
r = subprocess.run(["go", "test", "-tags", "df217lab", "-run", "TestDF217LabZstdFrame", "-count=1", "-v", "."], cwd=repo, capture_output=True, text=True,
                   env=dict(os.environ, DF217_CHUNKS=out))
print([l.strip() for l in r.stdout.splitlines() if "chunks ->" in l][0])
z = numcodecs.Zstd(level=0); t0 = time.perf_counter(); lib = sum(len(z.encode(c)) for c in cs); w = time.perf_counter() - t0
print(f"libzstd level 3: 240 chunks -> {lib}, {len(cs)*131072/w/1e6:.1f} MB/s")
mine = [int(v) for v in open(out + ".mine").read().strip("[]").split()]
print(f"this writer / libzstd = {sum(mine)/lib:.4f}")
bad = sum(z.decode(open(f"{out}.{i}.zst", "rb").read()) != cs[i] for i in range(240))
print("frames libzstd failed to decode exactly:", bad)
