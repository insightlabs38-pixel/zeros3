# MA3117 · Port typed describe dispatch onto the DF94 handler

MA2538 already found the URL round-trip overhead on its DF86/87
typed-envelope base. Compare only the minimal direct dispatch port
against the current DF94 inline native writer. Do not port the older
envelope formatter or re-implement the protocol. The ordinary GET
route still parses its real query and closure flags.

Check actual signed small and wide batches, escaped paths, standard
missing-object errors, and retained versions byte-for-byte. Compare
the old native path with itself as a timing control; do not report
network throughput from the serialization/dispatch measurement.
