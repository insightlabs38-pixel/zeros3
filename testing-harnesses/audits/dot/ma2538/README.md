# MA2538: do not turn already typed describe requests into URL strings

Keep the same descriptor implementation and verified lookup. Native v3
would otherwise percent-encode a typed bucket, key and retained tag, then
parse the fabricated query repeatedly in the v1 object handler. Pass
typed fields directly; the normal query endpoint parses its URL only
once. Preserve closure flags at v1, matching errors, field order and
signed-response bytes. A/A is extracted from exact sealed MA2527;
A/B fixtures use many small escaped and Unicode names. No new protocol
or response fields.

Result: all 18 arms matched exact handler output and the actual signed
native and v1 routes, including escaped names and normal errors.
At 48 entries the handler went from 0.354 to 0.170 ms and 242 to 130 KB
allocated. At 512 entries allocation fell from 2.53 to 1.36 MB
(23,626→6,682 allocation calls); wall time was too variable for a
large-lane speed claim. Three focused and two race groups passed.
Use the exact MA2527 sealed source as the base. MA2541 binds it to the
unchanged inputs at the official DF86/87 close.
