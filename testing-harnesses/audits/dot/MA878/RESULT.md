# MA878: explicit recompression resolves the observed SST price gap
Nine stores with pinned 4 KiB-target source-derived SST bodies: CDC, the normal archive policy's recompressed estimate, and `PriceCurrentStorage`. All old/retained outputs checked exactly; each expiry selected and applied two real historical removals and reopened. Both sides received explicit recompression, including fully live raw packs.

| Archive-policy disk change vs matched CDC | After ordinary reclaim | After explicit recompression | Latest only, after expiry + cold reclaim |
|---|---:|---:|---:|
| jq | +95.9% | −7.9% | −3.4% |
| nginx | +70.2% | −35.4% | −4.1% |
| curl (policy refused) | 0% | 0% | 0% |

The jq/native store moved from 1,867 raw records to 1,864 compressed and three raw; nginx from 3,667 raw to 3,667 compressed. The before/after physical difference was live data, not dead packs awaiting collection (dead bytes zero at both measurement points). `PriceCurrentStorage` refused all three families and matched CDC. Ordinary reclaim's positive endpoint is therefore not a reproduced error in the recompressed plan; the expected compression step simply had not been done. The latest-only gain is much smaller than the whole retained-history gain, even after the right lifecycle. No extrapolation to 16 KiB cold endpoints or non-ext4 allocation.

For the existing command-line policy, use current-storage pricing if you intend to leave new components raw, or budget the explicit recompression step (the repack flags are `-compression auto -recompress` on this source) before comparing realized savings. No flag/default or on-disk code changed.
