# MA3498: factor bucket XML intermediate allocations
Complete native signed response bodies match byte for byte in
ordinary/race, along with independent encoding/xml empty, escaped,
Unicode and extended-year cases. The old and trial serving paths
take the same lock and still emit one completed response.

At 4,096 entries, twelve requests per measurement:
- Stock: 40.64 MB cumulative, 51,965 allocations, median 40.3 ms.
- Direct from roster: 37.86 MB, 2,749 allocations, 34.5 ms.
- Reserve only: 21.47 MB, 51,560 allocations, 28.2 ms.
- Direct plus bounded reserve: 18.71 MB, 2,388 allocations, 25.1 ms.

Combined beat stock allocation and elapsed in all four balanced
pairs, with identical XML. At 64 entries cumulative allocation
726 to 464 KB; combined time 2.11 to 2.07 ms (3/4 favorable),
no large speed claim. Process-wide cumulative allocation is not
peak heap. These serving fixtures prepopulate the roster; MA3502
qualifies the standalone patch through real durable edits and reopen.
