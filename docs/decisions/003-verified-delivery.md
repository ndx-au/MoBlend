# Verified video delivery and frame retention

A P07 render job supplies the input frame list, digests and render settings.
Export takes the job lock, verifies the sequence, encodes with local FFmpeg,
then independently checks decoded count, cadence and stream details. It links
the verified MP4 into the destination without replacing an existing file. The
receipt binds the movie digest to its exact verified frame inventory. Receipt
publication precedes the movie link so a stopped export can leave a receipt
alone. A retry can commit it only with an identical verified candidate.

Pruning keeps the render and export evidence as historical records. A read-only
plan ties approval to the movie, frame directory, exact paths, file identities
and frame digests. Applying a plan locks the job, rechecks the movie and each
candidate, and removes eligible files through the frame directory handle.
Mismatched or shared files remain. Resume validates current files against the
progress record and renders absent frames again.

Storage estimates and measured project changes count allocated blocks across
declared roots. Inodes are deduplicated and external files can be reported
without claiming ownership. This reports scoped filesystem allocation. Device
free space can also depend on snapshots or shared extents.
