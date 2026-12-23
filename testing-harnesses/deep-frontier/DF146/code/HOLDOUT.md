# Held-out inputs, written before any of them was fetched

Development used DF143's four streams. These were used for no DF146 decision. First 2 MiB (whole lines) of:

| stream | source | kind |
|---|---|---|
| events | data.gharchive.org/2017-06-14-9.json.gz | wide JSON event log |
| weather | www.ncei.noaa.gov/pub/data/ghcn/daily/by_station/USW00023174.csv.gz | short telemetry rows |
| pageviews | dumps.wikimedia.org/other/pageviews/2024/2024-05/pageviews-20240512-030000.gz | space-separated counters |

A source that cannot be fetched is named as missing, not replaced after seeing results.

Arms, interleaved with rotated order in every round: the pin and this engine without IDs (A/A twice), with operation IDs,
DF143's append IDs, and the portable recipe of one receipt object per batch; for appends, one object per batch, and one
overwritten object. Batches 1, 16 and mixed. Then the server restarts and every request is sent again under its ID.

Kept only if every retry of every arm with operation IDs is answered `replayed`, the objects read back exactly, deep
verification passes, bytes written and journal bytes stay within the A/A spread of the same arm without IDs, and server CPU
and acknowledgement times are not beyond the A/A spread by more than 5%. Differences inside the spread are not claimed.

## Second set, written after the first run and before fetching

The first run failed the CPU rule in one arm: overwriting one object with IDs (`latest-op`) cost 76 to 88% more server CPU (medians per batch size),
because a new ID read every retained version of the key. The engine then got a derived index of the receipts per key. The
first set prompted that change, so it is confirmed on new streams, with the same arms, batches, rounds and rules:

| stream | source |
|---|---|
| events | data.gharchive.org/2019-10-08-17.json.gz |
| weather | www.ncei.noaa.gov/pub/data/ghcn/daily/by_station/USW00014922.csv.gz |
| pageviews | dumps.wikimedia.org/other/pageviews/2023/2023-11/pageviews-20231107-150000.gz |
