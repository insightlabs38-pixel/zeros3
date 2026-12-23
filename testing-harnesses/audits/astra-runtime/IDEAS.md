# Adjacent research

* Quantify how a restore client's early exit policy (checksum-only probe, metadata preview, full restore) changes its ideal request shape. Replay the same byte demand through a sequence of explicit Range requests and one cancellable GET. Measure round trips, overfetch and verified bytes discarded. Keep this client study separate from the server's read integrity and protocol.
