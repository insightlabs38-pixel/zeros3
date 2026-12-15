# MA3451: qualify optional large sparse redo quarantine
Combine the sealed bounded streamer and the tested large-extent path.
Enable only for old tails at least 8 MiB whose input file has physical
holes; keep the original small/dense/unsupported behavior. Do not
apply the fixed 64-extent budget rejected by MA3447. Use an independent
descriptor so extent seeks never affect the live journal fd position.
Require real sparse process-crash and restarted journal bytes, exact
quarantine SHA and block accounting, dense and small fallback, real
recovery/refusal, race, both builds and inverse. Optional alternative
to MA3443; not power-loss or general disk-use evidence.

An extent-discovery error returns to the original stream; a short
source during extent copying uses the original EOF-prefix behavior.
The staged extent attempt never publishes its partial temporary file.
