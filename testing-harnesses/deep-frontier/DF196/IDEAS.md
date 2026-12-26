# Beyond DF196
- **One commit for a prefix as of a time.** The store knows when each version was current, so "this prefix as it was on Tuesday" could be a server-side copy or a read-only bucket name, as generations of file trees have.
  Clients do it with a list of all versions now.
- **Versions in transactions.** A row form with an ID of its own and a marker would let `rename` and multi-object changes work in versioned buckets.
- **A list of versions without the whole key.** Rows of a key are one value of the namespace table. Splitting long ones would make overwrites and list pages of keys with 10^5 versions independent of their number.
