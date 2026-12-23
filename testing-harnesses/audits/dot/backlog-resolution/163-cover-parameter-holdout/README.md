# 163: Revisit native COVER segment and d-mer parameters

F15-I019. DF139 pinned 8c8941471b643db3f833a6246fb3f0795041c396 / engine 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Existing COVER uses k1024/d8. Parameterized test-only copy exactly reproduces existing k1024/d8 output bytes, then changes segment k and d-mer hash width. Fixed 32KiB dictionary; 16 training records interleaved with 32 distinct independent held blocks per actual source, CLDR/CRD and ELF panel. Encode using current native LZRC and fallback codecs; actual full native packs include both copies, verified. Native-selected comparator is allowed its ordinary in-pack training and trial ladder; this is deliberately a stronger reference than the disjoint-train controls.

| Actual pack bytes | Source | JSON | ELF |
|---|---:|---:|---:|
| Reset | 618503 | 130468 | 800944 |
| Current native selected | 588379 | 87677 | 775503 |
| 512/8 | 594552 | 94719 | 787988 |
| 1024/8 (native training shape) | 596048 | 88773 | 786413 |
| 2048/8 | 595510 | 86455 | 787325 |
| 1024/4 | 595976 | 91728 | 790033 |
| 2048/12 | 598279 | 84136 | 787302 |

The 2048/12 disjoint-trained JSON context beats existing native in-pack trial by 4.04% and the 1024/8 disjoint-trained control by 5.22%. Source and ELF lose against native selected for all parameters. JSON training CPU 75.98ms vs28.04ms 1024/8, encode CPU227 vs214ms, current native selection304ms plus encode161ms. Times are single actual runs and native selection offers retained trial outputs, so no universal encode claim. 21 native full packs all verify exact rows and context records. Source hashes retained.

Held broad default; supports F15's promising structured-only result and motivates extra candidate tested through existing current native in-pack selection, including diverse structured families and binary controls. Variant d4/d12 uses deterministic distinct hash projection; k1024/d8 control byte-equivalent, not a general claim about perfect d-mer hashing. No change to producer, dictionary format or verification. Reproduce Go1.27, GOMAXPROCS=2 and ZEROS3_LZRC131_ROOT with TestBacklogCover163.
