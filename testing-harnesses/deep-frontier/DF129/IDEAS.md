# DF129 ideas (beyond this mission), ranked by expected effect and evidence

1. **A read rate that follows use.** One exchange rate (4 KB per ms of a first read) serves archives and hot objects alike. A small
   per-family count of whole reads would let the rate rise where objects are read and fall where they never are. Needs a
   bounded, crash-tolerant counter and hysteresis, or it becomes a new source of churn; `archive` and `hot` bound its range.
2. **Changing the codec of a program in place.** LZRC against DEFLATE moved more read time here than the choice of base. A pass that
   recodes the programs of an existing record (same operations, same bases) could follow such a rate without
   planning, matching or proving a new delta. Prerequisite: item 1, and a price for the record rewrite.
3. **Windowed whole-read price.** For objects far above the 16 MiB program cache a deep program is decoded several times. The model
   could charge the distinct base blocks per 4 MiB window (DF127's base spread). It matters only for bodies of about 100 MB,
   so it needs a set of such histories first.
