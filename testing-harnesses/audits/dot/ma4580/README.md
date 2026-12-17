# MA4580: qualify the exact bounded restore-directory walk
This clean, standalone DF119/120 variant reads directory entries in
batches of 128 and sorts only child directories. It still fsyncs every
directory in the original pre-order lexical sequence before publication;
the final rename and destination-parent sync are unchanged.
The measured allocation improvement is the independent MA4568
24,576-file fixture, not a measured whole-restore speedup.

All six focused DF119 backup and recovery groups passed normally and
under race, including the ordinary signed remote proof and interruption
checks. One producer stamp, the exact inverse and both Linux builds
are recorded by run.sh. The copy-scratch and inventory ownership
changes are not included in this patch.
