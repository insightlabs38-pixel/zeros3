# MA290: keep the physical repack proof while removing duplicate reads

**EFFECTIVE in the opt-in keep-unchanged preflight.** MA289 rejected a decode-only shortcut. Here the replacement index/order/tier check and exact re-encode proof use the same opened pack. The caller reuses verifier scratch between serial candidates. This still verifies the pack's existing identity and physical name, every entry's codec, digest and logical length, the entire original native header/record/body proof, and matching output of the current encoder. The first index mismatch never triggers a full read. Not a default change to general repack.

| 1,024 valid members, local exact proof | Heap old → new | New wall / stock A/A |
|---|---:|---:|
| Raw records | 693,034 → 272,933 B | .674× / 1.096× |
| Compressible records | 629,679 → 252,262 B | .917× / .968× |
| Mixed records | 1,154,479 → 383,462 B | 1.000× / .957× |

One-open/no-workspace ablation at the same widths allocates 495 KB, 423 KB and 976 KB respectively. Deliberately nonmatching planned IDs produce the same refusal without reading the body; changing an index tuple keeps the no-body gate. Those negative controls are not expected frequency or generalized performance. Match acceptance, decoded proof visits and output bytes remain exact; sentinel rejection on the wrong identity happens earlier by design. 27 shape/width cells, six rotated paired rounds and duplicated stock controls. Native test also checks actual keep, rewrite and refusal through the existing repack path. [Reproduction](REPRODUCE.md).
