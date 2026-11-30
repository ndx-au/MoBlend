# Bounded lighting and motion

The environment map is a catalogue resource with a verified byte digest. It travels in the executable independently of the first-party blend pack. The runner supplies its fixed job path to Blender, which verifies the bytes, packs the image, and saves the environment as an editable World node tree. Resume compares the resource byte digest for jobs that selected it. A flat-world sequence retains the existing serialized identity shape.

Groups are single-level rigid parents. The declaration names objects explicitly, and their authored transforms apply in the parent's coordinate system. The group translates and rotates, while child scale and materials remain editable. The resolver qualifies group IDs and resolves group members using the existing module reference syntax. Group nodes have a separate cap of eight. Group animation uses the existing 64-track limit.

The block row supplies count, heights, width, and pitch to the same trusted mesh and Geometry Nodes construction as the existing column chart. This preserves existing chart behavior, material propagation and deterministic packed modifiers. The row exposes no arbitrary node groups or script inputs.

[Blender 5.3 Environment Texture](https://docs.blender.org/manual/en/latest/render/shader_nodes/textures/environment.html) · [Packed data](https://docs.blender.org/manual/en/latest/files/blend/packed_data.html) · [Object parenting API](https://docs.blender.org/api/5.3/bpy.types.Object.html)
