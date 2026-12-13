# MA2518: qualify a new directory client against a real legacy v3 peer

Compile the exact pre-projection server separately. The new client makes
a signed request with the additive projection flag; legacy must still
parse it and return the complete v3 descriptors. Verify signed conditional
publishing, all exact restored bytes, historical rows, no payload upload
for an already-present fixture, and exactly one native commit. Loopback
only, disposable fixture stores, no changes to either upstream branch.

Result: the unchanged older binary accepted one signed request containing
the additive flag, returned all 24 full legacy descriptors and accepted one
conditional commit. The new client uploaded zero payload, and every legacy
object and its historical row was verified in the separate process.
