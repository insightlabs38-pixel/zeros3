# MA3426: populated quiet-checkpoint cost and reopen holdout
Both arms retain the separately qualified MPU trigger. On 4,096
live keys, three interleaved pairs ran the same 18,574 valid
create/abort cycles at the real 16 MiB debt floor. The recheck
wrote one additional checkpoint of about 305 KB serialized
(15–19 ms to settle once the blocked first checkpoint was released).
Uncovered replay fell from 17.26–17.30 MB to zero in all pairs.

Per-open allocation median across eight warm shared opens per arm
fell from 35.32 MB to 12.80 MB, about 64%, all three pairs favorable.
Warm time favored the recheck in only two of three pairs, with outliers
in both arms. Retained multipart data, owner restart/deep verify and
96 sampled signed responses matched. A separate 768-key race pair
matched 32 signed responses and the covered-suffix result. This is a
quiet post-burst holdout, not a claim about sustained write load or
measured on-device write amplification.
