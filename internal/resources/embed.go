package resources

import "embed"

//go:embed pack/base.blend
var packFS embed.FS

//go:embed schema/v1.json schema/project_v1.json schema/module_v1.json schema/resdef_v1.json catalogue/v1.json templates/apply_scene.py fonts/DejaVuSans.ttf fonts/DejaVuSans.LICENSE agent/GUIDE.md worlds/quarry_04_puresky_1k.hdr
var contentFS embed.FS
