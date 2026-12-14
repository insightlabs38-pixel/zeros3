# MA3286: Unforced repeated ranges keep the wire win; unique and serial don't change bytes

Run stock grouped hedges, deferred verified-span admission and
duplicate stock in five counterbalanced triples per cell. Both
ordinary and race lanes have 90 exact receipts (2,400 exact signed
206 bodies and content ranges total). The no-repeat control uses
eight different manifest chunks. Origins are real signed loopback
S3 backed by physically offloaded fixture packs.

| Loopback case | A / deferred / duplicate A, origin response bytes |
| --- | ---: |
| Spread, ordinary, 0 ms delay | 592 / 128 / 592 KiB |
| Spread, ordinary, 8 ms delay | 592 / 128 / 592 KiB |
| Spread, race, 8 ms delay | 592 / 128 / 656 KiB |
| Unique ranges, either delay and lane | 128 / 128 / 128 KiB |
| Serial rereads, either delay and lane | 96 / 96 / 96 KiB |

Rows are arm medians; all ten ordinary spread pairs cut bytes and
their within-burst client medians beat both stock arms. Serial
delayed maxima had ordinary arm medians 9.74/9.85/9.56 ms and
race 12.41/11.91/12.69 ms. The earlier 48 ms observation did not
reproduce as a systematic serial penalty. Unique-range elapsed
controls vary and carry no performance claim.

The result supports qualifying [MA3288](../ma3288/PLAN.md) as a
standalone optional promotion patch, not changing the hedge retry
policy or extrapolating loopback times to provider p95. Original
serial/spread and later unique controls are separate fingerprints so
each already-qualified phase can be recovered by itself.
