# MA529: separated projection builder remains scope-only

Candidate source `9f11f7cae0a34aaef200f9b142e02e0351e7edb1737784af33e5f03ec66b46b2` on selected MA519. Keep the tested patch, **do not add it to the selected chain**.

- Actual Go 1.27 amd64 local frame: ordinary parser 1,936 bytes, monolithic MA525 5,792 bytes, split MA529 2,024 bytes. Splitting removed the initial large-frame difference, not the narrow CPU signal. Frame sizes are not an attribution of CPU time.
- 41,472 paired real wide/contrast range results, all exact and with equal input/representation/recipe identities. Six real 4 KiB cells saved at least 100 KiB per operation; allocation pairs show ~41–63% less for those six. HAR561 690,915→350,070 B/op; 1,024-column Snappy dictionary 4,075,483→1,905,486 B/op.
- 241,920 longer native narrow ranges, exact. The 4 KiB narrow CPU increases were **+3.1%, +4.0%, +4.9%, +7.0% vs direct baseline**; pair median relative to identical-binary alias was **+8.25%**, 2/4 pairs above +8%. Wall showed 3/4 above +8% versus alias. Narrow allocated bytes were flat. This narrowly avoids the preregistered automated rejection, so QA ran, but it does not make the patch a safe general choice.
- The previous dense 1,024 Snappy/dictionary concern did not repeat consistently against the alias; 1,024-column uncompressed 64 KiB CPU rose on both direct pairs but one alias was noisier. Don't claim an unqualified dense improvement.
- Eight direct parsed shape checks and actual dictionary overlap, old producer aggregate unchanged `a0597f077b95432f514ea37fd8cd61762e18645f8f2bb68191efe751f4f9f1c5` (17 witnesses). Focused race **125.129 s**, vet and single-file build passed.

Next [MA537](../MA537/PLAN.md) tests a different mechanism: reduce the standard segment's in-memory size, not which pages are materialized. No arithmetic addition of separate patch percentages. Raw logs can be decoded using `base64 -d FILE | gzip -d`.
