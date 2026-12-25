# Plan of the comparison, written before it ran (engine of commit "tests of membership, life, cuts ...")

Data: four consecutive releases of 11 Go modules from proxy.golang.org (x/text, x/net, x/tools, client_golang, cobra, gin, consul/api, mux,
bbolt, grpc-go, smithy-go; 20 000 files). Two owners per module, 22 in all, as two teams on one project: one has releases 1-3, the other 2-4.
Each owner has a bucket (three releases put over each other, a snapshot after each), a file tree (generations of the last two), and a volume (the last as a tar).
gorilla/mux and cobra were used to write the lab; the bounds are for all 22.

Arms: **own** 22 stores, each with its server; **one** store with 22 owners; **bare** the same store without owners (names only).
1. Bytes on disk after gc and compact: own at least 1.3 times one; one at most 1.005 times bare.
2. Memory of idle servers after a listing each: own at least 5 times one.
3. Everything of one owner removed, then gc and repack: own frees all at once; one frees what no other owner has. The others stay equal. Removal by hand on bare
   needs a list that the store does not have.
4. Owner of a root looked up: under 2 us. Loading 2000 owners of 5 roots each: under 250 ms, and nothing (under 5 ms) in a store with 10 000 trees and no owners.
5. Creating a snapshot of an owned bucket: at most 2.5 times the time of one without owner. Plain PUTs in a store with owners: within 3% of the pin (A/A beside it).
6. Detach and attach of the largest owner: under a tenth of the time of the same through `archive create` and `import`.
