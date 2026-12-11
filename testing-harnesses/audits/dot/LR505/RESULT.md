# LR505: measure what a cold preset really reads

Instrument the unmodified read operations of the native preset dictionary loader: ReaderAt bytes for validating pack layout, then bytes for its verified primary dictionary. Independently control manifest-cache state and dictionary-cache state on signed GETs backed by real locally staged preset packs. The chunk cache is disabled as a control. 512 timed GETs returned exact body bytes. This is local file-API traffic, not physical-device latency.

| Fixture | Per forced dictionary miss: layout reads | Layout bytes | Dictionary bytes |
|---|---:|---:|---:|
| 400 objects | 3 | 41,784 | 16,384 |
| 1,536 objects | 3 | 159,928 | 16,384 |

All of the layout and payload reads disappeared when the dictionary cache was warm, even with cold manifests. Conversely, warm manifests did not remove the cold preset load. The [earlier window model](../LR504/RESULT.md) did not include this full-index validation, so shrinking just the context data cannot erase the larger cold cost. The first follow-up should preserve validation while reducing temporary index allocation or duplicate concurrent validations, not skip proof checks.
