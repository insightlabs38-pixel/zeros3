"""Independent readers: restored files loaded by PyTorch and safetensors, and ZeroS3's derived tensors, against the original state.
usage: readers.py STATE RESTORED_DCP_DIR EXTRACTED.safetensors"""
import sys, torch
import torch.distributed.checkpoint as dcp
from safetensors.torch import load_file
from topo import load
want = load(sys.argv[1])
got = {k: torch.zeros_like(v) for k, v in want.items()}
dcp.load(got, checkpoint_id=sys.argv[2], no_dist=True)
bits = lambda t: t.contiguous().view(-1).view(torch.uint8) if t.dim() else t.reshape(1).view(torch.uint8)
bad = [k for k in want if not torch.equal(bits(want[k]), bits(got[k]))]
print("torch.distributed.checkpoint.load:", len(want), "tensors,", len(bad), "differ")
ex = load_file(sys.argv[3]); bad += [k for k in want if k not in ex or ex[k].shape != want[k].shape or not torch.equal(bits(want[k]), bits(ex[k]))]
print("extracted safetensors:", len(ex), "tensors,", len(bad), "differ")
sys.exit(bool(bad) or set(ex) != set(want))
