# Resume the direct first-run and packed-run tests

The initial build of each experimental test failed before any
case ran: the shared mustOK helper takes *testing.T, not testing.TB.
Narrow the harness helper types. The source experiment, scopes and
pass criteria are unchanged. The append-only serial roster retries
only these interrupted stages via MA4020 and MA4022. Do not replay
the independently passing stages.
