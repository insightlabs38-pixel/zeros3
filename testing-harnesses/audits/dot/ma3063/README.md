# MA3063 · Qualified exact reservation for multi-frame envelopes

[Standalone patch](sealed-df94-fused-envelope-reservation.patch)
against DF94-close `2cb714ae5c9124f409be5d433bbe2ff805f057f5`.
For four or more frames, it counts payload bytes when each payload
is selected and reserves output capacity once before copying. Keeps
frame policy, codec choice and one-to-three-frame paths unchanged.
O/P producer identities are regenerated; planner cache may rewarm.

Seven focused and seven race groups passed. Twelve envelope byte,
reference, layout and reconstruction cases matched the independent
stock encoder; exact reapply and both Linux builds passed.
[MA3058](../ma3058/README.md) found 26–57% lower allocation on actual
multi-frame release inputs. No whole-optimizer speed claim.
