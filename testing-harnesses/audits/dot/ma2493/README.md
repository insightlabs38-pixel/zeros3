# MA2493: qualify the compressed input scratch independently

MA2490 found a real whole-allocation effect where compression is heavily exercised. On exact cbc3466, use a worker-private scratch only for verified stored input on deflate, preset or blocked record paths whose returned logical bytes are independent of that buffer. Raw/native-dictionary records, ordinary readers, checksum and refetch paths retain their original semantics. Qualify a mixed physically verified pack fixture, ordinary rereads, serial/parallel and existing proof reports, with independent targeted races. No full time claim, data-format change, or upstream writes.

## Result
The uninstrumented candidate c1ec85dfc8e1b78a82615d1d886cd6d7c36bfd00 reapplied with zero fuzz. Five focused native tests and two targeted races passed. The physical mixed pack fixture contained both raw and compressed records and preserved both deep proof and ordinary object bytes under 1/4 workers. Use MA2490's measured allocation change only for comparable recompressed input; no full runtime gain was shown.
