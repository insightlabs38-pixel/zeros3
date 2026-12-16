# MA4548: measured ownership versus 32 MiB LRU charge

The actual offload-index LRU admitted 248 of 280 distinct local stub paths.
The controlled hardlinks share one genuine, verified 768-record index on
disk, but each admitted path owns separate wire and entry arrays in Go.
Tracked wire: 33,525,632 bytes. Parsed capacity: another 7,618,560 bytes.
The two arrays alone retained 41,144,192 bytes (39.24 MiB, at least 22.6%
over the 32 MiB nominal cache budget). Overhead from maps, allocator
rounding and clients holding references was not counted. Oldest evicted,
newest retained, with exact matching receipts normal and race.
This is not fleet prevalence, peak RSS, or the behavior of a single stub.
