Actual native archive compare, DF187 independent from 1378. Real 4096 keys ×3 versions, 12698 file records, captures snapshots, deletions and multichunk. Existing stable sort with one presized buffer preserves exact native plan/catalog/wire and verification. Full normal quiet phase alloc66.882→63.486MB (5.1%), mallocs488478→488457; incremental warm65.091→62.505MB (4.0%), mallocs480414→480394. Median full 206.6→236.6ms and warm incremental 209.9→221.0ms under noisy host; no demonstrated speed gain, modest allocation reduction, held reference pending a representative isolated profile. No production patch or combined claim.


Exact original historical artifact sha256: 456708234d0bb8a003cfc47ffe57c05f081f2e239778f6f23070aef37b2ee217. Independent study or checkpoint; not a cumulative patch.
