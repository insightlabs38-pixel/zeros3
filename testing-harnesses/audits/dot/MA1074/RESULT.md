# MA1074: LZ4 length words and output-capacity screen

All three valid input shapes, four sizes and explicit 255-byte boundary cases matched stock bits, consumed counts and sequence traces. Standalone Go pilot, no format change.

Pre-counting output capacity took random input from 1.20 MB to 0.79 MB allocated and the periodic case from 401 KB to 3.2 KB, but the mixed case allocated 606 KB instead of 401 KB and took 241 µs vs 124–125 µs in unchanged controls. Isolated bulk 0xFF writes and reads did not establish a reproducible aggregate win. Hold these candidates; apparent wins from one compressibility range would overfit the default.
