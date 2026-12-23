# Beyond this assignment

- **One commit for several streams.** A collector that holds many streams sends one small append to each. A request that
  appends to several objects would need one publication unit and one journal frame per object, but only one fsync; the
  existing batch publication could carry it.
- **Waiting reads.** A GET that waits until the object is longer than a given offset would let a reader follow a log
  without polling.
