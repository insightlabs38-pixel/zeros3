# LR220: price compact translation directories as actual packed bytes

LR214 cut directory bytes, but the native pack compressor, component count, index and filesystem rounding can shrink or erase the saving. [RubikFS, FAST 2026](https://www.usenix.org/system/files/fast26-huang.pdf) and [the September 2026 random-access cost study](https://arxiv.org/abs/2609.16731) motivate accounting for the complete representation rather than the codec alone.

Serialize both proposed and old directories with the same native member list, source payloads and programs. Put them into separate fsynced, verified native test packs and read the recipe and components back through the packed CAS. Verify exact native whole replay and 21 ranges per arm. The preview remains a passive blob, never installed as a new authority format. Test both native raw and compressed packs and price actual allocated bytes; a separate target-only native CDC pack shows the lower bound without a retained basis.

| Native compressed pack cohort | Old pack bytes | Compact pack bytes | Allocated bytes |
|---|---:|---:|---:|
| Actual gzip, 2,049 all-raw frames | 2,905,132 | 2,849,982 | 2,908,160 → 2,850,816 |
| Edited tar gzip, 8 translated frames | 7,762 | 5,734 | 8,192 → 8,192 |
| Edited tar gzip, 7 relative frames | 7,757 | 5,789 | 8,192 → 8,192 |

The 55.1 KB large recipe win survived native packing, but the target-only pack allocated just 1,335,296 B, versus 2,850,816 B for the complete two-sided representation. Smaller transformed fixtures lost no payload but got no filesystem-space win under native compression. The pack result does not answer whether a pre-existing, separately valuable basis can make this format competitive. Next run exact paired history controls with authentic archive data. No selection or production format change.

Reproduce on selected MA429 with the MA428 fixture, LR214 codec fixture, and this test. Run go test -run '^TestLR220PhysicalTranslationRecipeEconomics$' -v on a filesystem reporting st_blocks.
