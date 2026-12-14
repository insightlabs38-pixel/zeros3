# LR850 · Failure semantics of transaction group partitioning

The synthetic, deterministic model checked 5,080 cuts over 2,000
groups. For each cut the durable prefix's current values, history,
submission results and ordering matched independent prefix planning.
An error assigning the same outcome to the entire group would
mislabel successful members of earlier durable pieces. The sizing
unit is artificial. No engine path or on-disk log is exercised.

Do not add automatic partitioning under the existing completion
contract. The narrow rejection guard is independent of this model.
