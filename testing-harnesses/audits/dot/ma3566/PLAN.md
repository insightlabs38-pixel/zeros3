# Bounded post-capture multipart delimiter compaction
On the current MA3558 clean paging source, try collecting one
representative per delimiter group (last raw tuple, not first).
Apply after releasing Store.mu. Preserve byte-exact signed pages
and continuation pairs, including multi-character delimiters,
hidden groups, repeated file uploads, raw leaf objects and UTF-8.
Use first-64 density screen and a 1,024-row hard extra budget.
If either fails, retain the exact incumbent snapshot. Include
flat, sparse and one-third unique cases so promising dense
results do not hide overhead. No new update-path index.
