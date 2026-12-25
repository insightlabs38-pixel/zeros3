# DF186 ideas (beyond this assignment)

1. **Budgets for typed roots.** Volumes, trees and streams commit through their own roots (`publishStaged`); a scope member such as `volume:ID` would need their written bytes at that commit.
2. **Admission of native sync at negotiation.** The client knows the object's size before it sends chunks; a reservation token in the reply would refuse in time. It changes the protocol.
3. **A scan that starts from the last one.** The live graph of maintenance already knows most manifests; unique bytes from it would cost what changed, not the namespace.
