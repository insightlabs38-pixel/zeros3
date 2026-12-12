# MA2168: Validated generation query in durable grouped publication

Native publication compares the existing full record decode against a generation query using the same validations but no retained field arrays. It holds the existing publication lock, generation fence, group selection and sync counts fixed. All 70 native store copies publish through the real appender, generate byte-identical grouped journal files and reopen exact objects.

| Pin pieces | Paired allocated bytes | CPU | Wall |
| ---: | ---: | ---: | ---: |
| 1 | 0.991× | 0.969× | 0.923× |
| 64 | 0.927× | 1.010× | 0.998× |
| 1,024 | 0.928× | 1.105× | 1.076× |
| 4,096 | 0.893× | 0.901× | 0.944× |

All seven allocation pairs improve at 64+ pieces. Timings across the durable path are mixed; no general speedup is established. The representation control allocates the same amount because it still validates the full root. Next test the incremental benefit over already-qualified full decoder sizing (MA2167), typed closure checking (MA2158), and wide framing (MA2162) together. Reproduce on pinned DF81 by running MA2163's generator, then MA2168 and the included test.
