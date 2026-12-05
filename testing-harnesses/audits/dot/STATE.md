# ZeroS3 Dot research state

- MA80 EFFECTIVE; closed DF40 71441eebdf2d614abc7c912fd19a150460d65c1b, contiguous 114778–116244. Dictionary and 1,633,984 transform pairs independently validated; true native decoder passed 142 external streams, five native codec/authority tests, two race checks, eight signed post-reclaim whole/range reads, build and vet.
- Next MA81 at 116245, the Brotli streaming encoder, hash table size/workspace reuse and entropy writer. Recheck upstream for an expressly closed revision before changing the source pin. See MA80/NEXT.md.
- LR48 PARTIAL 06e2bd1ab2fcdafdd1c1e81b16211d6af75c84f8 and MA79 EFFECTIVE 877fd3e1dfa5403e3f120c6444b774cd8cdc87c3. Publish only on audit/dot.
