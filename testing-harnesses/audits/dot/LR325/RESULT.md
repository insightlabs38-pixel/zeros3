# LR325: after native delta removal, bounded candidates still lose

Checked 610 actual native non-delta roots (130 changed curl, 240 wide curl, 240 wide nginx) from pinned LR324 deep-policy stores. All root hashes matched and all 6,100 native LZRC root decodes/independent route checks were exact. No native format change.

| Surviving cohort | Native root payload | Unbounded shared model | Global ≤16 KiB | Global ≤64 KiB | Local ≤16 KiB |
|---|---:|---:|---:|---:|---:|
| curl broad | 305,878 | 382,574 | 394,679 | 382,574 | 443,296 |
| nginx broad | 396,888 | 432,165 | 470,440 | 437,646 | 497,481 |
| changed curl | 352,909 | 271,605 | 432,139 | 407,115 | 377,025 |

Only the changed-curl unbounded model beats native encoded root payload (23.0% lower simulated bytes); it needs a 524,296 B decoded component, adds up to 115,568 cold shared bytes, and keeps 115,632 bytes pinned in the deletion shadow. The closest safe-state lane, 16 KiB locals, is still 6.8% larger than native root payload. No measured signed range, physical component format or whole-store saving. [LR326](../LR326/PLAN.md) narrows to moderate local caps on exact surviving roots before claiming there is a viable middle ground.
