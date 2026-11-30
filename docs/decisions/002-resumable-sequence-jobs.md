# Resumable sequence jobs

P07 makes a full sequence job the unit of recovery. A job identity binds the
canonical runbook, trusted script, pack, font, resolved project inputs, host and
selected Blender version/build. The effective engine and device settings come
from Blender before frame work begins. A retry that reuses frames must agree
with both.

The Blender process renders into a private stage. Go reads only published files
from that stage, decodes and hashes each PNG, then syncs its final location and
the updated progress snapshot. If a process dies between publication and the
snapshot write, the next invocation renders the unrecorded frame again. The
manifest marks success after the complete inventory passes verification.
Cooperating render and downstream commands use a stable advisory lock in the
job directory. Blender inherits the lock while it runs so an abrupt CLI exit
does not allow a second process to take over concurrently.

Same-job resume requires matching inputs. A bounded edit uses a fresh job.
The initial reuse proof compares one text material's step-evaluated base color
at each frame and checks the rest of the canonical scene and render inputs for
equality. It copies frames with matching digests and retains source identity in
the progress snapshot. Other animation and scene changes use a full render.
