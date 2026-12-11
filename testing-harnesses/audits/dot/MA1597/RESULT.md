# MA1597: avoid a reader allocation and short result vectors per recycled task

DF73/74 plus MA1596 metadata reuse. Test separate storage for the
pack reader and then an inline four-record result/error table.
The request still consumes verified bytes in order; buffers and
result slots remain owned by that task until consumer release.
Five pairs over fragmented Git/FFmpeg objects, 60 exact signed
whole/interior streams.

| Shadow arm | Median allocations per four responses | Median allocated bytes |
|---|---:|---:|
| Metadata reuse only | 11,969 | 1,056,304 |
| Inline reader | 11,345 | 986,416 |
| Inline reader + short results | 10,097 | 961,472 |

The short-result path handled 624 runs per four responses.
The missing allocations match 624 readers plus two result vectors
per run. CPU varied considerably, so no speed claim. All shadow
arms use an enlarged task shape for controlled comparison; the
measured byte difference does not charge the full layout tradeoff
against the earlier production shape. Next test lazily allocated
short-run workspace on independent fragmented and contiguous
holdouts before selecting it.
