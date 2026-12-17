# MA4802: snapshot restore's best-effort closing call

The completed restore prints its outcome before its deferred
session DELETE returns. The default transport has no overall
response timeout, so this optional cleanup can keep the process
waiting even after all data and reports are durable. A test-only
budget must not change any user data, restore acknowledgment or
ordinary healthy cleanup. Compare real signed session state under
fast close, slow reply after close, and cancellation before close.
Leaving a real index cached is a tradeoff: four slots and one
byte budget, 15-minute lazy expiry (pruning only when the existing
policy is run). Do not choose a default deadline from this fixture.
