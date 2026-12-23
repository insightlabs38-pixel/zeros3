# Held-out runs, written before any input was fetched

No input was used for a DF147 decision; development used synthetic JSON lines only. Records are lines drawn from:

| corpus | source | kind |
|---|---|---|
| gh | data.gharchive.org/2019-03-06-11.json.gz (first 20 MB unpacked) | wide JSON events |
| apache | raw.githubusercontent.com/elastic/examples/master/Common%20Data%20Formats/apache_logs/apache_logs | access log |

A source that cannot be fetched is named as missing. Arms: `pin-a`, `pin-b` (the same pin binary: A/A) and `new`. One
fresh server per run, arms of a round back to back, order rotated, three rounds, 2.5 s of load. Cells (S streams, W
appends of one stream under way; fsync as the disk gives it, or with 1 or 5 ms added, which stands for a slower device
and is **synthetic**):

- apache: S1; S16; S64; S256; S16 +1 ms; S64 +5 ms; S256 +5 ms. gh: S64; S64 +5 ms.
- PUT controls: 1 and 64 clients; 16 clients +1 ms; 64 clients +5 ms.
- Even arrivals (Poisson, open loop): 1500 appends/s over 64 streams +5 ms; 1500 PUT/s over 64 clients +5 ms.
- Mix: 32 streams beside 8 clients that PUT 200 KB objects.
- One stream: `new` with W 16; both arms with the client joining the records itself (16 at a time). Skew: S32 with W 32 on the first.

Kept only if every object reads back exactly, no request fails, no control (S1, PUT 1, open loop) is worse than the A/A
spread, and S64 and S256 +5 ms at least double. Differences inside the A/A spread are not claimed.
