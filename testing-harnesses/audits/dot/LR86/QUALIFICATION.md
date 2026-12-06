# LR86 qualification

Both builds passed seven focused top-level tests, including a frozen mixed-word carry case, duplicate and loose copies, damaged primary fallback, locality ordering, tier rebalance and pipelined repack crash recovery. The native receipt is identical: 402 source records, 174 already verified copies, expected replacement and retired pack counts, 15,086,646 replacement bytes and identical output pack ID. Deep live object and store verification passed.

Candidate passed two repeats each of four race tests (eight top-level passes): mixed partial words, duplicate/loose surviving copy and tier rebalance. Go vet and standalone build passed with Go 1.27. No full root suite, production deployment or end-to-end performance claim. Preferred build is unchanged.
