"""testdata/df162-layouts.tar.gz: one small state as PyTorch 2.16 and safetensors write it. usage: fixture.py WORKDIR OUT.tar.gz"""
import io, os, subprocess, sys, tarfile, torch
w, out = sys.argv[1:]
g = lambda r, c, t: ((torch.arange(r).reshape(-1, 1) * 31 + torch.arange(c)) % 251).to(t)  # compresses well, and no two places nearby are equal
sd = {"h.0.o_proj.weight": g(192, 256, torch.float32), "h.0.q_proj.weight": g(256, 192, torch.int16),
      "h.0.norm.weight": torch.ones(192), "lm_head.weight": g(300, 64, torch.float32)}
os.makedirs(w); torch.save({"model": sd, "optim": {}}, f"{w}/state.pt")
subprocess.run([sys.executable, os.path.join(os.path.dirname(os.path.abspath(__file__)), "topo.py"), f"{w}/state.pt", f"{w}/l", "hf1", "mp2", "dcp:2", "dcp:3", "dcphf:2"], check=True)
os.makedirs(f"{w}/l/pt"); torch.save({"module": sd, "iteration": 7}, f"{w}/l/pt/model.pt")
with tarfile.open(out, "w:gz", compresslevel=9) as t:
    for d, _, fs in sorted(os.walk(f"{w}/l")):
        for f in sorted(fs):
            i = tarfile.TarInfo(os.path.relpath(f"{d}/{f}", f"{w}/l")); b = open(f"{d}/{f}", "rb").read(); i.size = len(b); t.addfile(i, io.BytesIO(b))
