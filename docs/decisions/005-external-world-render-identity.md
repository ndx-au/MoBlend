# Bind external world lighting to its payload digest

P10 uses the selected external world UUID and the verified file digest in the
runbook, sequence identity and completion manifest. Catalogue worlds retain
their asset ID and digest. Both render modes verify the payload before Blender
loads it and verify the bytes Blender packed before recording the world
identity in the editable scene. The external payload remains in the local
library during render. The packed scene can reopen without that library.

Resume resolves the current resource library before opening the job, then
compares identity with recorded progress. An external world has no extracted
catalogue file in the job directory. A legitimate repin changes render identity
and blocks both resume and reuse from the prior job. The Blender process checks
the digest again before work begins.

[World binding workslice](https://github.com/ndx-au/MoBlend/issues/41) · [Recovery workslice](https://github.com/ndx-au/MoBlend/issues/42) · [Blender 5.3 environment texture](https://docs.blender.org/manual/en/5.3/render/shader_nodes/textures/environment.html)
