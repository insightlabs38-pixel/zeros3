"""Development state: a small decoder (Qwen's names) with AdamW moments, random values. usage: gen_dev.py OUT.pt [layers]"""
import sys, torch
out = sys.argv[1]; L = int(sys.argv[2]) if len(sys.argv) > 2 else 6
torch.manual_seed(216); h, f, v, kv = 512, 1536, 8192, 128
shapes = {"model.embed_tokens.weight": (v, h), "lm_head.weight": (v, h), "model.norm.weight": (h,)}
for i in range(L):
    p = f"model.layers.{i}."
    shapes.update({p + "self_attn.q_proj.weight": (h, h), p + "self_attn.k_proj.weight": (kv, h), p + "self_attn.v_proj.weight": (kv, h),
        p + "self_attn.o_proj.weight": (h, h), p + "mlp.gate_proj.weight": (f, h), p + "mlp.up_proj.weight": (f, h), p + "mlp.down_proj.weight": (h, f),
        p + "input_layernorm.weight": (h,), p + "post_attention_layernorm.weight": (h,)})
model = {k: (torch.randn(s) * 0.02).to(torch.bfloat16) for k, s in shapes.items()}
optim = {}
for k, s in shapes.items():
    optim[f"optim.state.{k}.exp_avg"] = torch.randn(s) * 1e-3
    optim[f"optim.state.{k}.exp_avg_sq"] = torch.rand(s) * 1e-6
    optim[f"optim.state.{k}.step"] = torch.tensor(1000.0)
torch.save({"model": model, "optim": optim}, out)
print(len(model), sum(t.nbytes for t in model.values()) / 1e6, sum(t.nbytes for t in optim.values()) / 1e6)
