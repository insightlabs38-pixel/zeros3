# MA3265: Separate one logical hedge from its transport retries

The sharing trial's failure lane issues one logical hedge but
the standard remote transport retries transient responses up to
five times. A failed alternate should not be confused with one
on-the-wire GET. Compare that existing path to a one-attempt lab
control under permanent and one-time 503s, with the correctly
signed original response still outstanding. Track actual loopback
requests, logical hedge-byte telemetry, success before release,
and exact eventual bytes. Verify ordinary demand keeps retries.
A cap that saves failure-case traffic can lose recoverable early
answers; don't change defaults from this diagnostic alone.
