# Unit 676 v2 — exact rank acceleration with unchanged stock dense traversal
V1 direct bit iteration passed independent exact arithmetic but introduced 15–30% projection-kernel overhead in dense control despite an inactive bitmap; never accepted. V2 keeps the stock loop literally and materializes active digest-ordered IDs into one reusable buffer only for already admitted sparse evaluator state. Dense/small use the original g.layoutOrder and original inner loop. Extra scratch is proportional to active IDs, bounded by total layout. No native format or pricing changes. V1 full panel may still finish; use the exact same already completed stock baseline, do not repeat. Producer identity and exact replay, native normal and focused race still pending.


Exact original historical artifact sha256: 333940fab8166363865cc5b2d9d83dd958469e187ecf9ebf94d1c23dc93698e8. Independent study or checkpoint; not a cumulative patch.
