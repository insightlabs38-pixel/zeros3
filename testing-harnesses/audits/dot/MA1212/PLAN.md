# MA1212: compact immutable remote read-index metadata independently

The cache currently retains the wire index and an array of
pointer-bearing rows, charged only for wire bytes. Keep the verified
wire buffer and a dense nonpointer prefix of payload starts, and
search the original sorted offsets. Benchmark parse and exact positive/
negative lookups separately on several real pack shapes. Retained
variable byte accounting excludes cache-map and index-header overhead;
do not change the default cache budget until signed mixed-cache tests.
