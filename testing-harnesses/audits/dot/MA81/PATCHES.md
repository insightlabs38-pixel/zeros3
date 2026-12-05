# Patch manifest

All paths apply to zeros3.go only. Selected source is closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b; no wire or dependency change. The only beyond-range context is the existing Derive setup and its private probe, plus the authorship-neutral comment of the demonstrated LR48 pruning rule.

- selected.patch: exact combined qualified source including the LR48 short-block filter. Applies directly to DF40 and after the MA80 decoder patch. Do not also apply the separate LR48 filter.
- after-lr48.patch: same compiled code replacing only MA81 components when the already published LR48 short-block filter is applied. Requires LR48's brotli-short-block.patch first and preserves its two explanatory comments.
- shortwrite.patch isolates the error/early-stop behavior independently.
- sparse.patch and grow.patch were broad prototypes and failed the cheap warm control.
- bits.patch and entropy.patch were exact tested alternatives, not selected. variants.py recreates initial slot width trials.

SHA-256:
957b545f13fbbc7e75d47f41f77788463dab6dde363c24c44fb14b3234212870  patches/after-lr48.patch
c68d7020dab3d6bfa14e36a9c1d04c8c405e7169f5f189412e521683a2f7b631  patches/bits.patch
abaa8810c986fccebe62659a87bb41a8db8005d9c2a0760ddbe0c574ebba0a48  patches/entropy.patch
5e1be043f1b1d010f9816aa3f1d23358fc08c987d70c56da28efae40745d17da  patches/grow.patch
40d50590db8bd1ad8321f68bd89dfea029ce34b14f47282f22af35f268601c94  patches/selected.patch
df0c05e3ca9ef449296454a18b7a7d0f7edba11390ec1f4011df4d98b64eeb5b  patches/shortwrite.patch
a57ef7ecd339a3e1386e455ad99e3f91eb3b5c5fd54cfcd9299d9b24986e8d5c  patches/sparse.patch
