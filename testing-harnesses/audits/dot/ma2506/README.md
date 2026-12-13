# MA2506: guarded shared local descriptor in real v1 sync

Take the MA2504 method through actual signed v1 sync on the immutable integrated source. Open lazily only for a real missing read, check the current path's identity before using the handle, and fall back to the original per-read routine on any guard or positional-read failure. Continue to rehash every chunk and retain the existing commit mutation checks. Compare duplicate stock with the candidate on fresh destinations, exact real curl-archive bytes and public stats, while counting actual opens and guarded reads. No bulk change or rollout claim.

## Result
All 12 native signed transfers produced exact archive bytes and equal public stats. The guarded candidate consistently opened once rather than 80 times and served all 80 missing ranges off that descriptor. Whole signed-loopback medians were 49.2 ms candidate versus 48.3/44.2 ms stock, with no useful time gain. Leave this as an experiment, not a v1 default. MA2504's method-level benefit did not carry through the full operation.
