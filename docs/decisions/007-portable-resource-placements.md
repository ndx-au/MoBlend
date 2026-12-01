# Pack portable material images and bound model imports

P12 gives the native plane one UV layer with its four local XY corners on the unit square. Texture sets require a mesh with an active UV layer. Validation rejects native targets whose topology is already known. Blender checks imported meshes after loading the selected datablock. Per-object material slots let repeated placements share mesh data while representing separate finishes.

Explicit Blender library names match the requested datablock exactly and use the reference returned by the append operation. An omitted name keeps Blender's first available datablock of that type. Pack newly imported file images from approved companion paths before saving. Source assets may also contain packed images. The saved scene can reopen without the source library.

The current glTF import contract is one standalone mesh object. Reject other import shapes before publishing scene output. This preserves the same local geometry for every placement and avoids saving stray objects from an incomplete hierarchy.

- [Blender 5.3 Manual, UV texture spaces](https://docs.blender.org/manual/en/5.3/modeling/meshes/uv/uv_texture_spaces.html)
- [Blender 5.3 Manual, packed data](https://docs.blender.org/manual/en/5.3/files/blend/packed_data.html)
- [Blender 5.3 Manual, glTF](https://docs.blender.org/manual/en/5.3/addons/import_export/scene_gltf2.html)
