# MA3091 · Bulk DELETE response allocation

Signed replay matched all 875 response bodies and 25 encoding/xml
oracles. A size hint on emitted XML rows used 9–29% fewer allocated
bytes in every pair of five non-small, nonempty lanes. Empty quiet and
small replies did not benefit. Presizing row slices alone saved
0–3%; timing was mixed and the identical-path control shifted too.
Advance only the response buffer to clean qualification in MA3102.
No response-row, queue, format, or throughput change is claimed.
