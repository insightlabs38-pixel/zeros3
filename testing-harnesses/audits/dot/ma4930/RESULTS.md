# MA4930: one loop helps projection, not enough to replace typed history decode

Both loop forms matched every ordinary/race typed result and malformed-prefix/trailing-data diagnostic. In the 4,096-version case the projected arms halved allocation (8.176→4.048 or 4.047 MB for six decodes), with 5/5 ordinary wall wins and 4/5 race wall wins. The typed arms retained identical allocation, but ordinary CPU/wall usually failed to beat both controls (1/5 for pointer-loop and 2/5 for stack-loop at that size). Stock control timing moved materially between MA4926 and MA4930, so improving on that older wall median is not evidence of a faster typed decoder.

No global decoder change. The independent clean whole-store streaming candidate leaves typed decoding untouched. For a deeper projection route, reuse the already-specialized historyRoots parser and compare exact typed fallback, rather than changing the typed hot path or shipping a third validation grammar.
