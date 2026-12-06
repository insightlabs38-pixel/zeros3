# MA114 pricing checkpoint

Native output is unchanged across the full 174-cell matrix. The code patch is an exact-base candidate: normal/race/standalone qualification is still in progress. The five independently rotated native processes (with A/A) measure 2.35 MB/72,087 fewer allocations for Newtonsoft encode, and 2.22 MB/65,799 fewer for System.Text.Json encode. Whole-operation timing is much noisier and is not the release gate.

The stage ablation found that repCLRowOf and repCLValOf allocated tiny slices for fixed token-table sets. The row-only variant reduces Newtonsoft body validation from 32,732 to 49 allocations; combining it with monotone validation removes the rest. At the same exact geometry and callback order the combined fixture's validation went from 1,378 to 368 µs. Body collection has a separate lazy fallback on backwards physical offsets. Scratch signatures preserve independent conflict handling; do not stack packed conflict bits by default.
