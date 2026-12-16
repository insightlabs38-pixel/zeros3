# MA4186: close the normalized CLR matching direction on these genuine pairs

Six conditions on each of three official adjacent managed assembly pairs.
Use the actual byte-exact native XD framing, retain the originally matched
program outside accepted replacements, and independently coalesce adjacent
same-source COPY or ADD runs. Full exact decoding; no managed binary execution.

Coalescing the clipped generic control restores **the exact original encoded
program** for all three pairs. That removes the earlier 3–22% clipping
confound. Normalized matching still does not deliver smaller deltas:

| Pair | Generic | Raw body overlay | Normalized overlay + joining |
|---|---:|---:|---:|
| CodeAnalysis.Common | 1,480,052 B | 1,480,380 B | 1,489,538 B |
| Newtonsoft.Json | 20,197 B | 20,209 B | 20,311 B |
| System.Text.Json | 40,336 B | 40,351 B | 40,534 B |

The selected normalized regions add 9.5KB/114B/198B, despite abundant
shared shapes; a cheap local cost understates the real compressed
program effects. Counting an old dependency retained solely for the
delta would also lose against each independent target. Do not port.
This closes same-layout adjacent CLR skeleton normalization on these
holdouts. A future fundamentally different program codec or holdout is
not ruled out, but more tuning of this selector is not a priority.

All 18 native program hashes and three exact DLL witnesses agree ordinary/race.
