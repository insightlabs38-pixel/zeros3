# LR417: test the SST typed block-layout footprint (staged)

After checked SST parsing, place common validated block dimensions and trailer/predictor bytes in narrow fixed rows; retain only nonempty recipe/explicit fields in separate sidecars. This is in-memory geometry, not persistent format. Measure real sparse/exception shares, capacity and independently retained heap on valid wide and hard-codec inputs, then inflate and compare exact whole/range output and physical fetch counters. Do not infer serving CPU from this memory screen.
