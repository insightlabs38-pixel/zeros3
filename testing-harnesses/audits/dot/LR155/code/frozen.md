# LR155 frozen key-lane study
Native byte-exact page keys, original object values, original page
boundaries and original decoder verify census. Compare current
front coding, common page prefix, delta-coded shared prefix lengths,
delta with a packed short pair, and 16-row restart windows.
New lanes charge a mode byte per page; restart windows do not charge
a random-access offset index and therefore get optimistic storage.
Evaluate actual Git tree and four synthetic families; repeated
selectivity-free scan tests measure the key lane, not Store wall time.
No promotion without >=2% whole-page byte savings on Git plus one
independent synthetic, no materially worse timing, and a subsequent
full migration proof. Count rounded 4 KiB bytes in a no-repartition
model. Preserve useful negative mechanisms.
