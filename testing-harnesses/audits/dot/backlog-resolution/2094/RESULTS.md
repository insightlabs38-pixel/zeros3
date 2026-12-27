# Accepted independent bounded tar scanner, preferred over pure2088

Exact DF219 owner standalone, normal/race/producer/replay all0. Exact incumbent/pure2088/bounded2094 three-arm canonical record and item SHA identities, actual upstream PubLayNet55 complete JSON/PNG samples in sorted and deliberately reordered part sequence with independent Python IDs; ordinary large 32MiB and 16MiB+128KiB noncanonical samples. Report matched median of four pairs.

|Real workload|Stock / pure / bounded CPU ms|Stock / pure / bounded actual ReaderAt bytes|Stock / pure / bounded alloc MB|
|---|---:|---:|---:|
|Real sorted|51.851 / 30.252 / 28.465|16,527,360 / 16,527,360 / 16,527,360|37.508 / .134 / 1.013|
|Real reordered|61.510 / 41.290 / 38.458|16,527,360 / 32,960,395 / 16,527,360|37.591 / .099 / .977|
|Large both > cap|139.786 / 78.008 / 82.051|33,556,480 / 67,110,912 / 67,110,912|72.530 / .077 / .058|
|Large + small retained|68.508 / 48.277 / 44.368|16,910,336 / 33,818,624 / 33,687,552|36.594 / .063 / .167|

Actual real reader calls sorted/reordered1512 stock→334 bounded; pure800/1382. Bounded small part retention avoids real reordered extra I/O entirely while retaining ~1MB total allocations. Large out-of-order unretained parts still require re-read; this is an explicit bounded-memory tradeoff, not a new sample-size ceiling. No claim these logical ReaderAt bytes equal remote GET/device bytes. Pure2088 exact native complete CorpusBuild and malformed ordinary duplicate/truncation controls were fully qualified; bounded alternative preserves those algorithms and exact canonical output and independently passed full gates. Preserve both alternatives, integrate only preferred bounded patch. Future actual shaped cold remote pricing or spool for very large reordered samples if justified. No new persisted format or user switch.
patching file zeros3.go
fc32887f9c736ddcc2b3b512390c77f8f3688155
d7d281b3e8c118f5db02f64bed9c1a78f742fb8087d4e410fd8dc7972f3f1c2e  zeros3.go
