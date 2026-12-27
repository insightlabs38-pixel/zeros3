# DF226 ideas beyond this assignment

1. **State and place in one commit.** A consumer that writes its own state as objects could put them and its receipt into one DF188 transaction: exactly once into object storage, not only into a file.
2. **Proof across segments.** A running digest of segment links in the catalog would let a receipt prove the whole history before it, not only its own segment; it needs a new row field and a fence for older readers.
3. **Retention by holds' lag.** An owner policy such as "keep while a hold is younger than its lease and the stream holds less than N bytes" would bound what holds together keep, beside each lease.
