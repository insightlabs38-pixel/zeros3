# LR998: align extents rather than every narrow checkpoint frame

**Research transfer.** [Poppins, December 2026, §§4.1, 7](https://arxiv.org/pdf/2612.15109)
uses page-aligned *outer* plane extents that pack smaller entropy blocks behind an
index. Test this separation, not its GPU pipeline, rANS, or 32 MiB slice sizes.
[ZipLLM, NSDI 2026, §§4, 6](https://www.usenix.org/system/files/nsdi26-wang-zirui.pdf)
motivates respecting tensor boundaries for exact deduplication; it does not imply
a page per tensor. [HydraServe, NSDI 2026](https://www.usenix.org/system/files/conference/nsdi26/nsdi26spring_lou_prepub.pdf)
motivates on-demand fetch controls, not a claim that our request orders reproduce
its multi-worker behavior.

**Reproduce.** `python3 ma4168/acquire.py`, then
`python3 lr998/experiment.py ma4168/data ma4168/fixtures.json lr998`.
Three authentic whole randomized Safetensors (Llama/BERT/T5, 23/100/110 tensors);
108 ext4 archives, independently reopened table, byte-identical full SHA-256 each.
Controls separate plain contiguous, raw tensor-boundary, tensor byte-shuffled,
and grouping adjacent tiny same-type tensors up to 16 KiB. Compare packed,
every-frame alignment, and 4KiB-aligned outer groups bounded at 256KiB decoded.
All have table and tags included. (No engine/dedup, GPU, direct-I/O or speed claim.)

At 64KiB, page-aligning every tensor-shuffled frame inflated BERT **438→758KB**;
aligning the outer groups used **442KB**. T5 **3.84→4.14MB**, or **3.86MB**
with outer alignment. Llama **2.12→2.40MB**, or **2.14MB**. BERT/T5 benefit
far more than large uniform frames because their short tensors waste pages.
Tensor-aligned unshuffled storage before alignment stays within 1% of the
plain contiguous controls; the packed compression gain mostly comes from shuffle.

Grouping reduced BERT frames **105→29**, T5 **173→100**, Llama **86→68**.
But for cold small tensor prefixes, BERT re-fetched **848KB vs 187KB** and
T5 **1.08MB vs 315KB** with no decoded cache. At 64KiB decoded cache,
grouping shrank T5's measured application `pread` **315→311KB** and modeled
page-cover **762→459KB**, while BERT still read more application bytes
(**187→209KB**) despite lower calculated page-cover. Frame re-use drives the reversal.

Keep inner read boundaries independent from outer alignment. If testing
adjacent tiny-tensor grouping in ZeroS3, include real verified-cache hits under
competing entries; do not promote grouping or infer device I/O from page-cover.
