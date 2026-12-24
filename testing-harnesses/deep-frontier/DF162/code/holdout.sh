# usage: holdout.sh PYTHON : in a directory with conv.safetensors neox.safetensors qwen.safetensors s142.safetensors s143.safetensors; writes the layouts of HOLDOUT.md
P=$1; D=$(dirname "$(readlink -f "$0")")
$P - <<'X'
import re, torch
from safetensors.torch import load_file, save_file
q = load_file("qwen.safetensors"); save_file({k: v for k, v in q.items() if k == "model.norm.weight" or (m := re.search(r"layers\.(\d+)\.", k)) and int(m[1]) < 5}, "qwen5.safetensors", {"format": "pt"})
torch.manual_seed(162); c = load_file("conv.safetensors")
save_file({k: torch.randint(0, 256, (v.nbytes,), dtype=torch.uint8).view(v.dtype).reshape(v.shape).clone() if v.dim() else v for k, v in c.items()}, "noise.safetensors", {"format": "pt"})
X
for s in conv noise qwen5 neox; do $P $D/topo.py $s.safetensors $s hf1 mp8 dcp:3 dcp:4x2 dcphf:3 hf4 2>&1 | grep -E 'Error|error:' ; done
$P $D/topo.py s142.safetensors s142 dcp:3 2>&1 | grep -E 'Error|error:'; $P $D/topo.py s143.safetensors s143 dcp:3 dcp:4x2 2>&1 | grep -E 'Error|error:'
mkdir steps; mv s142/dcp3 steps/a; mv s143/dcp3 steps/b; mv s143/dcp4x2 steps/c; rmdir s142 s143
