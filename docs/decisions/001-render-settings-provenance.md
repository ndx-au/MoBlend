# Record render settings from Blender

P06 adds an optional scene engine. The declaration and runbook name Blender's engine directly. CPU Cycles remains the default. An explicit Cycles selection compiles to the same runbook as omission, preserving legacy byte identity.

The trusted script writes `render_settings.json` after rendering with the engine and sample setting reported by Blender. It records the Cycles device or the EEVEE GPU backend and renderer when available. The Go runner verifies engine, samples and the Cycles device before publishing the completion manifest. The manifest uses the observed values. The editable scene retains the engine and samples for a separate reopen check.

The process-level `render --timeout` sets the Blender subprocess budget. The EEVEE scene time limit is disabled so it cannot end sampling early. Renderer observations stay outside the deterministic runbook. Later recovery work can use them to check whether an existing frame came from compatible render settings.

[Renderer workslice](https://github.com/ndx-au/MoBlend/issues/22) · [Blender 5.3 sampling manual](https://docs.blender.org/manual/en/5.3/render/eevee/render_settings/sampling.html)
