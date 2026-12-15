# Clean optional wide multipart completion snapshot
Use the default existing implementation below 512 requested
parts. At or above 512, check the first 32 identity/ETags
before allocating, capture the remaining immutable pointers
under the same lock, and check suffix and sizes outside it.
Retain the exact error order and commit point. MA3608 models
valid validation contention, not full huge object completion;
account for changed runtime/number of background attempts.
Known early-after-32 error is slower; keep as scoped optional
alternative. Real signed large error and immutable roster
checks plus short successful read/replace/race, both builds.
