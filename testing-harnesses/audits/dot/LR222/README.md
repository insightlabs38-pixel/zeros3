# LR222: native translation works on two naturally related release pairs

Confirm the paired-pack result on original [Lua 5.4.8/5.4.9 releases](https://www.lua.org/ftp/) and [nginx 1.28.2/1.28.3 releases](https://nginx.org/en/download.html), rather than another manually edited copy. Use the Lua project's published checksums and verify both nginx release signatures against the [official source-release signer](https://nginx.org/en/pgp_keys.html). The corpus is pinned by full digests. No downloaded code is built or executed.

Compare original release gzip bytes, and separately recompress each real archive's original tar bytes with the same fixed Go gzip settings. The latter is a control, not a suggestion to rewrite signed releases. Both packed translation variants use exactly the same stored source and program components. The baseline likewise stores both versions through native chunking and compression. Verify the native whole bytes and 26 ranges per packed translation arm.

| Original signed/distributed pair | Translated frames | Paired CDC allocation | Native translation allocation | Compact preview allocation |
|---|---:|---:|---:|---:|
| Lua 5.4.8 → 5.4.9 | 9/9 | 749,568 B | 442,368 B | 442,368 B |
| nginx 1.28.2 → 1.28.3 | 43/43 | 2,576,384 B | 1,363,968 B | 1,355,776 B |

Existing relative translation saved about 41% and 47%, respectively. The new directory saved no allocated space for Lua and just 8 KiB for nginx. Standardizing the producer worsened absolute translated storage on both pairs by introducing more frames, even though translation remained useful versus each matched CDC baseline. Together with LR221, producer compatibility is a screening signal, not a reason to recompress genuine history. Prefer testing the existing format on more genuine releases over adding this wire mode for the marginal gain. No default or format change.

Reproduce at selected MA429 with MA428, LR214, LR220 and LR221 test helpers. Run code/acquire.sh via sh into a disposable directory; set LR222_INPUT to that directory and run go test -run '^TestLR222NaturalReleasePairs$' -v.
