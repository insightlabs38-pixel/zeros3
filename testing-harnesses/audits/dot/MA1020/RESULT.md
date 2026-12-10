# MA1020: native 16 KiB frame comparison confirms lower narrow pack-read bytes

Separate experimental 16/32 KiB builds with isolated stores. Both used exact target filtering and identical original source manifests. ABBA order across four processes; 4,608 exact signed native ranges and twelve whole restores after archive/reopen. No cross-build layout compatibility or new production format. File-read bytes are actual local pack ReadAt returns, not OS device I/O or WAN bytes.

| Release family | Warm 4 KiB p95 returned pack bytes, 32→16 KiB | Ext4 pack allocation increase |
| --- | ---: | ---: |
| jq | 290,729 → 235,109 (−19%) | +4 KiB (+0.17%) |
| nginx | 595,114 → 491,537 (−17%) | +4 KiB (+0.17%) |
| curl | 597,327 → 303,329 (−49%) | +12 KiB (+0.18%) |

Fresh metadata-cache 4 KiB results retained the same direction (−18%, −17%, −47%). Both repeats per engine returned identical physical-byte counters. In the 64 KiB lane, 16 KiB frames sometimes required one or two additional pack calls. Local timing was mixed, especially wider nginx and fresh jq; curl small improved, but two process pairs do not establish a portable latency gain. The bandwidth trade is real in these fixtures; keep as a candidate for narrow/bandwidth-limited archives, not a default or a new incompatible format proposal.
