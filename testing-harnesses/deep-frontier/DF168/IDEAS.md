# Beyond DF168
1. **Freeing dead records in place.** Large opaque records could be punched out of a sealed pack without writing the rest; trims write 1.5-4 bytes for a byte freed. Verification, protection sets,
   offload and copies of a store all assume that a pack's bytes never change, so it needs a format of its own.
2. **Prices per coder for joint rewrites.** They still use two byte-days a stored byte, 3-10 times too little for text. An honest price would make fewer of them and larger stores.
