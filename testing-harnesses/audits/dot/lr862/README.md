# LR862 · Reuse a fresh physical proof only when maintenance can coincide

[Declarative IO, OSDI 2026, §§3.4–4.4](https://www.usenix.org/system/files/osdi26-athlur.pdf)
shows how maintenance overlap can be captured by ordering fresh reads
inside real deadlines. The paper relies on sealed immutable data and
lets the operation perform its own leased read. It does not license
reusing an old checksum verdict.

ZeroS3 already reuses successful streamed remote proofs within deep
Verify. A separate scrub of the same packs is the remaining overlap.
Its full body scan and record-level diagnostics are not identical to
the normal Verify report. A future same-run experiment may reuse a
successful complete physical proof for an unchanged, leased file.
It cannot replace journal, manifest, logical object or representation
checks. A failed or replaced pack keeps each existing report path.

The replay moves only the scrub check inside its allowed interval,
never the independent verify operation. A merge always uses the
same pack generation and a single fresh read. It retains every
deadline and never raises any slot's byte demand. Across five seeds,
two-slot flexibility avoided 14.5% of modeled physical proof bytes
at dense stable overlap, 9.9% under generation changes and 3.9% at
sparse overlap. With no flexibility the corresponding range was
1.2–3.3%. These are upper bounds for healthy pack-proof traffic
under synthetic arrivals, not savings for all Verify I/O.

No scheduler, format change, durable proof cache or periodic lag
is proposed. First measure the actual pack overlap and wire/extent
reads together, after the MA3137 byte-accounting control.
