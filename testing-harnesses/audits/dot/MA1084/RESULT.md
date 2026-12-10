# MA1084: narrow definition-level inputs, held

The byte-native standard and explicit hybrid encoders preserve exactly the same level streams (all supported definition widths, repeated and mixed runs, explicit padding, V1 and V2). Native signed transport was not timed. Normal and race receipts matched full and short native replay bytes and fetch statistics.

Whole wide plain and Snappy save exactly 884,752 allocated bytes each, less than 1% of their total. LZ4 allocation improved about 1%; Brotli overall measurements varied substantially. Timing controls did not support a broad gain. Do not default the generic-specialization change; MA1088 tests whether avoiding level materialization altogether pays for itself.
