# Offline world lighting

Run `blendctl assets describe quarry_04_puresky` to inspect the installed environment asset. A scene or project entry can select it with these settings inside `scene`:

```json
"world_hdri": {
  "asset_id": "quarry_04_puresky",
  "rotation_deg": 90,
  "strength": 0.75
}
```

`rotation_deg` rotates the environment about world Z. It accepts values from −360 to 360 and defaults to 0. `strength` scales the background shader from 0 to 16 and defaults to 1. A selected HDRI takes precedence over `world_color`. Transparent film hides the sky in the PNG while preserving its lighting.

The CLI embeds the original 1K Radiance bytes and records their SHA-256 in the completed job. Blender packs the image into the editable scene, which can be moved and rendered offline. The declaration selects a catalogue ID. It accepts no local file path or URL.

## Asset notice

**Quarry 04 Pure Sky**, Poly Haven. Distributed under CC0 1.0 Universal. The embedded file is the official 1K Radiance download, SHA-256 `2143eff53d3af36675cda40426415502887ffc170507f94f82c73fd53c4b5e3c`. [Asset page](https://polyhaven.com/a/quarry_04_puresky) · [License](https://polyhaven.com/license) · [Original file](https://dl.polyhaven.org/file/ph-assets/HDRIs/hdr/1k/quarry_04_puresky_1k.hdr)
