"""Continue training a public model for a few steps on local text and keep full state after each: trusted local lab input.
usage: train.py MODELDIR OUT STEP[,STEP...] [freeze=SUBSTR]   writes OUT/step-N.pt {model: {...fp32}, optim: {...}}"""
import glob, os, sys, torch
from transformers import AutoModelForCausalLM, AutoTokenizer
src, out, steps = sys.argv[1], sys.argv[2], [int(x) for x in sys.argv[3].split(",")]
freeze = [a[7:] for a in sys.argv[4:] if a.startswith("freeze=")]
torch.manual_seed(162); os.makedirs(out, exist_ok=True)
tok = AutoTokenizer.from_pretrained(src)
m = AutoModelForCausalLM.from_pretrained(src, dtype=torch.float32)
for n, p in m.named_parameters():
    p.requires_grad = not any(f in n for f in freeze)
opt = torch.optim.AdamW([p for p in m.parameters() if p.requires_grad], lr=1e-5)
text = "".join(open(f, errors="replace").read() for f in sorted(glob.glob(os.path.dirname(os.__file__) + "/a*.py")))
ids = tok(text, return_tensors="pt").input_ids[0]
names = [n for n, p in m.named_parameters() if p.requires_grad]
for step in range(1, max(steps) + 1):
    i = torch.randint(0, len(ids) - 257, (4,))
    x = torch.stack([ids[j:j + 256] for j in i])
    loss = m(x, labels=x).loss
    loss.backward(); opt.step(); opt.zero_grad()
    if step in steps:
        st = opt.state_dict()["state"]
        o = {f"optim.state.{n}.{k}": v.clone() for j, n in enumerate(names) for k, v in st[j].items()}
        torch.save({"model": {k: v.clone() for k, v in m.state_dict().items()}, "optim": o}, f"{out}/step-{step}.pt")
        print(step, float(loss), len(o))
