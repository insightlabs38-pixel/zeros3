# LR464: do online hints improve survivor relocation?

Prior ZeroS3 LR297 directly measured native last-reference death and
found birth-cohort placement unreliable. Instead of changing intake,
only partition survivors of packs that a simulated maintenance pass
would already select. This borrows the relocation-only distinction,
not the claim about device WAF, from [DOGI FAST26, §§3–4](https://www.usenix.org/system/files/fast26-kim-jeeyun.pdf).
[MiDAS FAST24](https://www.usenix.org/system/files/fast24-oh.pdf)
motivates charging extra streams. [MINOS FAST27](https://www.usenix.org/conference/fast27/presentation/guo)
is abstract-only here; it motivates a constrained hindsight comparison.
[DisCoGC FAST26](https://www.usenix.org/system/files/fast26-bian.pdf)
does not justify punching holes in ZeroS3's checksum-bearing packs.
[ACOS FAST26, §3.3](https://www.usenix.org/system/files/fast26-baron-updated.pdf)
provides an object-store control for ranking already-eligible rewrites
by reclaimable data after grace, not proof that deduplicated chunks
share the same lifetime as their owning objects.

Reuse pinned curl/nginx/jq release histories and native SHA census
from LR297. The actual native fixture reaffirms record framing and
exact liveness. At each modeled maintenance cutoff, test stock order,
provenance age, prior relocation, presence in the earliest still-live
snapshot, and separately a future-aware oracle. Prediction may see
only past or present data; exact native mark is used to select legal
candidate survivors, not learned from future events. The oracle
alone receives future death. Limit to at most eight source packs
per pass, and bracket at four. Charge all sealed output pack headers,
record and index entries, rounded allocation, and temporary old-plus-
new coexistence. Compare one and two maintenance passes per cutoff.

Do not pursue production placement on these short traces unless the
two independent transfer families lower carry at the same or better
final footprint and peak allocation. A relocation counter that
survives reboot would itself need metadata; the model does not select
a new format. Run actual pack compaction and holdout with extended
retention before making any WAF or physical disk claim.
