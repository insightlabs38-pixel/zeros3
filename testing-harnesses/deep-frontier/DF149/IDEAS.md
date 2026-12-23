# Beyond DF149
1. **Vectored edits.** One request with many ranges would spare a remote client most of the 200 us that HTTP and signing add to a 4 KiB
   write. An adapter inside the server (DF160) does not need it.
2. **Waiting for a generation.** A read handle that follows the head at each publication would let a replica or a backup track a volume without polling.
3. **Protected logs.** A second copy of the flush log in another failure domain would give flushed edits the protection that packs have.
