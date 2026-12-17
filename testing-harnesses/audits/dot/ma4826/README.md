# MA4826: bounded portable-frame hash, slower prototype

Native standalone trial using extracted pristine DF123/124
legacy descriptor emitter. Both normal/race checked exact
SHA across prefix, payload and CRC32C; empty/nil, invalid
time, boundary integers, plain/sparse/dense escaped rows.
No current engine, page authentication or wire change.

On 70,000 plain entries, ordinary whole-frame allocation
19.74 MB becomes 34 KB, with median hash time roughly 30–32
to 35 ms. Sparse escapes: 19.94 MB→0.38 MB but slower.
Dense escapes: 25.97→11.23 MB with 44–45→69 ms. Race
allocation savings persist, but elapsed is materially worse.
Do not treat either path as a general CPU or storage win.
Next test exact sizing without allocating escaped strings twice.
