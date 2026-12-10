# MA867: do not transfer the range result to whole SST replay
The DF63 native whole decoder handled 108 exact timed reads across three shapes, nine rounds and four arms; a separate counter rules out accidentally timing an SST range dispatch. Tested one trusted typed parse (T), skipping initial offset vector only when opening at zero (V), and both.

| Fixture | T CPU / allocation | V CPU / allocation | T+V CPU / allocation |
|---|---:|---:|---:|
| narrow hard-codec control | .966 / .992 | .931 / .999 | .964 / .991 |
| wide uncompressed | 1.211 / .978 | 1.004 / .999 | 1.106 / .977 |
| wide Snappy | 1.203 / .970 | 1.055 / .999 | 1.144 / .968 |

Ratios are median paired candidate/baseline. Typed-only reduced allocations 2–3% but won only 2/9 and 1/9 wide CPU pairs; zero-offset-only saving was <0.2% of full allocation. Neither whole change selected. This collector retains output for byte equality (roughly 55–75 MB total allocation per 8–11 MB output); test direct streaming SHA-256 without a full collector separately before attributing wide timing to a source-level effect. Range-only MA866 stays independent.
