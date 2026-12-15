# LR939: bounded overlap for exact checkpoint verification

[FAST '26 ParaSync](https://www.usenix.org/conference/fast26/presentation/zhang-zhihao-parasync)
pays close attention to dependencies between checksum and data placement,
then overlaps independent phases. [pFSCK](https://www.usenix.org/conference/fast21/presentation/domingo)
uses parallelism within checking tasks as well as across tasks.
[FAST '25 GogetaFS](https://www.usenix.org/conference/fast25/presentation/pan)
shows the value of removing duplicate metadata work but changes the
metadata ownership design. Inference for ZeroS3: reuse read bytes while
keeping existing ordered SHA-256 and per-page/row integrity contracts.
Do not replace the digest with combinable page checks or adopt a new
format for this experiment.

`node model.js` checks coverage of every page, gap and footer, preserving
strict file-order input and exact span size. It compares four verifier
lanes with one through four simultaneously permitted slab lifetimes at
three sizes and two synthetic read rates. Times are model ticks, not
storage or Go measurements; resident bytes count input slabs only.

With 1 MiB slabs at the modeled slower rate, two slots reduced balanced
ticks 1,472 to 1,322 but doubled slab residency to about 2.09 MB.
Three or four slots did not help balanced or history-heavy traces.
A legal oversize singleton is the negative control: it retained more
than 1 MiB on its own, and longer overlap bought more scheduling room at
higher memory. Small files gained effectively nothing. Keep one shallow
pipeline as a potential follow-up, not a default.

MA3748 first compares stock duplicate logical reads, single-page stream,
and bounded parallel verification waves on exact native generation bytes.
A complete production integration would still need ownership, seeding,
error classification, journal replay and normal/race checks.
