# D44-I5: native prepared DEFLATE at wider record geometry
Independent unmodified DF139 8c8941471b643db3f833a6246fb3f0795041c396 / engine blob 93e4d6b121baf1c85a95bea369802a5ec3e09c7c. Original prepared DEFLATE path is native for independent records up to 4KiB. Compare existing pdEncoder directly at 8/16/32/64KiB with exact current native static/numeric/deflate selection on five authentic source families (CLDR/CRD, historical Go code, scientific values, actual compiled Go executable, real wheel). Twelve dispersed records per size/family, 300 exact per arm; existing native decodePackPayload verifies each record's full SHA and bytes. All 4KiB baseline payload sizes match exactly. Framing included at current default 68 B/record, no context or physical pack claim in this isolated record test.

| Family | 8KiB wide vs actual native | 16KiB | 32KiB | 64KiB |
|---|---:|---:|---:|---:|
| CLDR/CRD | -1.81% | +1.30% | +4.71% | +13.69% |
| Go source | -1.12% | +0.90% | +2.49% | +4.33% |
| scientific array | +58.51% | +52.11% | +49.29% | +40.96% |
| compiled ELF | +2.84% | +4.48% | +5.25% | +6.60% |
| compressed wheel | +0.06% | -0.82% | 0% | 0% |

Payload differences, negative favors prepared-wide. Much faster isolated text encode at 8KiB: CLDR 14.3→1.07ms, source 11.5→1.99ms for 12 records; scientific/current native numeric must remain available and dominates storage. Direct prepared coding is not automatically a better planner price: absolute-price errors and CPU included. At 32/64KiB source and opaque data its price CPU sometimes exceeds current approximate price, and physical storage worsens; no blanket width expansion.

Resolution: isolated screen supports a narrowly focused 4–8KiB independent-DEFLATE branch (without changing the independent preset context size or disabling existing native numeric/static alternatives). Test actual production selection and correct price consistency on real small objects; proposed broad standalone prepared replacement is rejected. No new patch in this pass, no cumulative work.
