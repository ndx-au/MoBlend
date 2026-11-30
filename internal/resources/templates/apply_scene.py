"""Trusted MoBlend apply script — reads scene_data.json; never eval user strings."""

from __future__ import annotations

import hashlib
import json
import math
import os
import struct
import sys
from pathlib import Path
from mathutils import Matrix

import bpy

DATA_NAME = "scene_data.json"


def srgb_hex_to_linear(hex_color: str) -> tuple[float, float, float, float]:
    h = hex_color.lstrip("#")
    r, g, b = (int(h[i : i + 2], 16) / 255.0 for i in (0, 2, 4))

    def chan(c: float) -> float:
        return c / 12.92 if c <= 0.04045 else ((c + 0.055) / 1.055) ** 2.4

    return (chan(r), chan(g), chan(b), 1.0)


def clear_to_empty() -> None:
    bpy.ops.wm.read_factory_settings(use_empty=True)


def ensure_camera(scene, cam: dict) -> bpy.types.Object:
    data = bpy.data.cameras.new(cam["id"])
    obj = bpy.data.objects.new(cam["id"], data)
    bpy.context.collection.objects.link(obj)
    obj.location = cam["location"]
    obj.rotation_euler = [math.radians(v) for v in cam["rotation_euler_deg"]]
    fl = cam.get("focal_length_mm")
    if fl:
        data.lens = float(fl)
    scene.camera = obj
    return obj


def ensure_light(light: dict) -> bpy.types.Object:
    data = bpy.data.lights.new(light["id"], type=light["type"])
    data.energy = float(light["energy"])
    if light.get("color"):
        data.color = srgb_hex_to_linear(light["color"])[:3]
    if light.get("size") is not None and hasattr(data, "size"):
        data.size = float(light["size"])
    obj = bpy.data.objects.new(light["id"], data)
    bpy.context.collection.objects.link(obj)
    obj.location = light["location"]
    if light.get("rotation_euler_deg"):
        obj.rotation_euler = [math.radians(v) for v in light["rotation_euler_deg"]]
    return obj


def assign_material(obj: bpy.types.Object, mat_spec: dict, name: str) -> None:
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    nodes = mat.node_tree.nodes
    links = mat.node_tree.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    bsdf.inputs["Base Color"].default_value = srgb_hex_to_linear(mat_spec["base_color"])
    rough = mat_spec.get("roughness")
    if rough is not None:
        bsdf.inputs["Roughness"].default_value = float(rough)
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])
    if obj.data.materials:
        obj.data.materials[0] = mat
    else:
        obj.data.materials.append(mat)
    # Propagate material to Geometry Nodes modifiers that expose a Material input (e.g. column_chart).
    for mod in getattr(obj, "modifiers", []) or []:
        if mod.type != "NODES" or mod.node_group is None:
            continue
        mat_id = None
        for item in mod.node_group.interface.items_tree:
            if getattr(item, "in_out", None) == "INPUT" and item.name == "Material":
                mat_id = getattr(item, "identifier", None)
                item.default_value = mat
                break
        if mat_id and hasattr(mod, "properties") and hasattr(mod.properties, "inputs"):
            sock = getattr(mod.properties.inputs, mat_id, None)
            if sock is not None:
                sock.value = mat


def make_form(form: str, name: str) -> bpy.types.Object:
    if form == "cube":
        mesh = bpy.data.meshes.new(name + "Mesh")
        obj = bpy.data.objects.new(name, mesh)
        bpy.context.collection.objects.link(obj)
        verts = [
            (-0.5, -0.5, -0.5),
            (0.5, -0.5, -0.5),
            (0.5, 0.5, -0.5),
            (-0.5, 0.5, -0.5),
            (-0.5, -0.5, 0.5),
            (0.5, -0.5, 0.5),
            (0.5, 0.5, 0.5),
            (-0.5, 0.5, 0.5),
        ]
        faces = [
            (0, 1, 2, 3),
            (4, 5, 6, 7),
            (0, 1, 5, 4),
            (2, 3, 7, 6),
            (1, 2, 6, 5),
            (0, 3, 7, 4),
        ]
        mesh.from_pydata(verts, [], faces)
        mesh.update()
        return obj
    if form == "plane":
        mesh = bpy.data.meshes.new(name + "Mesh")
        obj = bpy.data.objects.new(name, mesh)
        bpy.context.collection.objects.link(obj)
        mesh.from_pydata(
            [(-1, -1, 0), (1, -1, 0), (1, 1, 0), (-1, 1, 0)],
            [],
            [(0, 1, 2, 3)],
        )
        mesh.update()
        return obj
    if form == "cylinder":
        import bmesh

        mesh = bpy.data.meshes.new(name + "Mesh")
        bm = bmesh.new()
        bmesh.ops.create_cone(
            bm,
            cap_ends=True,
            cap_tris=False,
            segments=32,
            radius1=0.5,
            radius2=0.5,
            depth=1.0,
        )
        bm.to_mesh(mesh)
        bm.free()
        mesh.update()
        obj = bpy.data.objects.new(name, mesh)
        bpy.context.collection.objects.link(obj)
        return obj
    if form == "triangular_prism":
        mesh = bpy.data.meshes.new(name + "Mesh")
        obj = bpy.data.objects.new(name, mesh)
        bpy.context.collection.objects.link(obj)
        hx = 0.4330127018922193  # sqrt(3) / 4 (circumradius 0.5)
        verts = [
            (0.0, 0.5, -0.5),
            (-hx, -0.25, -0.5),
            (hx, -0.25, -0.5),
            (0.0, 0.5, 0.5),
            (-hx, -0.25, 0.5),
            (hx, -0.25, 0.5),
        ]
        faces = [
            (0, 2, 1),
            (3, 4, 5),
            (0, 1, 4, 3),
            (1, 2, 5, 4),
            (2, 0, 3, 5),
        ]
        mesh.from_pydata(verts, [], faces)
        mesh.update()
        return obj
    raise RuntimeError(f"unsupported form {form}")


def make_text(spec: dict, font_path: Path) -> bpy.types.Object:
    curve = bpy.data.curves.new(spec["id"], type="FONT")
    curve.body = spec["text"]
    if font_path.is_file():
        font = bpy.data.fonts.load(str(font_path))
        curve.font = font
    curve.size = float(spec.get("size", 1.0))
    curve.align_x = "CENTER"
    curve.align_y = "CENTER"
    curve.extrude = float(spec.get("extrude", 0.05))
    curve.bevel_depth = float(spec.get("bevel_depth", 0.01))
    obj = bpy.data.objects.new(spec["id"], curve)
    bpy.context.collection.objects.link(obj)
    return obj


def _append_object(pack_blend: Path, object_name: str) -> bpy.types.Object:
    before = {o.name for o in bpy.data.objects}
    with bpy.data.libraries.load(str(pack_blend), link=False) as (data_from, data_to):
        if object_name not in data_from.objects:
            raise RuntimeError(f"pack missing object {object_name}")
        data_to.objects = [object_name]
    appended = [o for o in bpy.data.objects if o.name not in before]
    if not appended:
        # Name collision: find by name
        obj = bpy.data.objects.get(object_name)
        if obj is None:
            raise RuntimeError(f"failed to append {object_name}")
        return obj
    obj = appended[0]
    if obj.name not in bpy.context.collection.objects:
        bpy.context.collection.objects.link(obj)
    return obj


def _append_node_group(pack_blend: Path, group_name: str) -> bpy.types.NodeTree:
    before = {g.name for g in bpy.data.node_groups}
    with bpy.data.libraries.load(str(pack_blend), link=False) as (data_from, data_to):
        if group_name not in data_from.node_groups:
            raise RuntimeError(f"pack missing node group {group_name}")
        data_to.node_groups = [group_name]
    added = [g for g in bpy.data.node_groups if g.name not in before]
    if added:
        return added[0]
    ng = bpy.data.node_groups.get(group_name)
    if ng is None:
        raise RuntimeError(f"failed to append node group {group_name}")
    return ng


def load_asset(asset_id: str, name: str, pack_blend: Path, params: dict | None = None) -> bpy.types.Object:
    params = params or {}
    if asset_id == "base_cube":
        obj = _append_object(pack_blend, "MoBlend_BaseCube")
        # Duplicate mesh/material data so instances do not share mutations.
        if obj.data:
            obj.data = obj.data.copy()
        obj.name = name
        return obj

    if asset_id == "block_row":
        count = int(params.get("count", 5))
        heights = params.get("heights", [1.0] * count)
        width = float(params.get("width", 0.4))
        spacing = float(params.get("spacing", 0.6))
        return make_block_bank(asset_id, name, pack_blend, heights, width, spacing)

    if asset_id == "column_chart":
        values = params.get("values") or [0.2, 0.5, 0.8, 0.4, 0.65]
        if not isinstance(values, list) or not values:
            raise RuntimeError("column_chart requires params.values array")
        if len(values) > 12:
            raise RuntimeError("column_chart supports at most 12 values")
        values = [max(0.0, min(1.0, float(v))) for v in values]
        bar_count = int(params.get("bar_count") or len(values))
        bar_count = max(1, min(12, bar_count))
        values = values[:bar_count]
        while len(values) < bar_count:
            values.append(0.0)
        bar_width = float(params.get("bar_width") or 0.4)

        spacing = max(bar_width * 1.5, 0.5)
        return make_block_bank(asset_id, name, pack_blend, values, bar_width, spacing)

    raise RuntimeError(f"asset {asset_id} not bindable")


def make_block_bank(asset_id, name, pack_blend, values, bar_width, spacing):
    start = -0.5 * spacing * (len(values) - 1)
    coords = [(start + i * spacing, 0.0, 0.0) for i in range(len(values))]
    mesh = bpy.data.meshes.new(name + "Mesh")
    mesh.from_pydata(coords, [], [])
    mesh.update()
    attr = mesh.attributes.new(name="bar_value", type="FLOAT", domain="POINT")
    for i, v in enumerate(values):
        attr.data[i].value = v

    obj = bpy.data.objects.new(name, mesh)
    bpy.context.collection.objects.link(obj)
    ng = _append_node_group(pack_blend, "MoBlend_ColumnChart")
    ng = ng.copy()
    ng.name = f"MoBlend_ColumnChart_{name}"
    mod = obj.modifiers.new("MoBlendChart", "NODES")
    mod.node_group = ng
    # Blender 5.3+: modifier inputs live on mod.properties.inputs.<identifier>.value
    inputs = mod.properties.inputs
    if hasattr(inputs, "Socket_2"):
        inputs.Socket_2.value = bar_width
    else:
        # Per-instance fallback: set group interface default before evaluation.
        for item in ng.interface.items_tree:
            if getattr(item, "in_out", None) == "INPUT" and item.name == "Bar Width":
                item.default_value = bar_width
                break
    obj["moblend_asset_id"] = asset_id
    obj["moblend_bar_values"] = values
    return obj


def apply_transform(obj: bpy.types.Object, spec: dict) -> None:
    if spec.get("location") is not None:
        obj.location = spec["location"]
    if spec.get("rotation_euler_deg") is not None:
        obj.rotation_euler = [math.radians(v) for v in spec["rotation_euler_deg"]]
    if spec.get("scale") is not None:
        obj.scale = spec["scale"]


def configure_world(scene, sc: dict, args: dict) -> None:
    hdri = sc.get("world_hdri")
    if not hdri and not sc.get("world_color"):
        return
    world = bpy.data.worlds.new("MoBlendWorld")
    scene.world = world
    world.use_nodes = True
    tree = world.node_tree
    bg = next(node for node in tree.nodes if node.type == "BACKGROUND")
    if not hdri:
        bg.inputs["Color"].default_value = srgb_hex_to_linear(sc["world_color"])
        return

    path = Path(args["world_hdri"])
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    if digest != args["world_hdri_sha256"]:
        raise RuntimeError("world HDRI bytes do not match the catalogue")
    image = bpy.data.images.load(str(path), check_existing=False)
    image.pack()
    if image.packed_file is None:
        raise RuntimeError("world HDRI could not be packed")
    image.filepath = "//world_environment.hdr"

    coords = tree.nodes.new("ShaderNodeTexCoord")
    mapping = tree.nodes.new("ShaderNodeMapping")
    mapping.vector_type = "TEXTURE"
    mapping.inputs["Rotation"].default_value[2] = math.radians(float(hdri.get("rotation_deg", 0)))
    texture = tree.nodes.new("ShaderNodeTexEnvironment")
    texture.image = image
    texture.projection = "EQUIRECTANGULAR"
    tree.links.new(coords.outputs["Generated"], mapping.inputs["Vector"])
    tree.links.new(mapping.outputs["Vector"], texture.inputs["Vector"])
    tree.links.new(texture.outputs["Color"], bg.inputs["Color"])
    bg.inputs["Strength"].default_value = float(hdri.get("strength", 1))
    world["moblend_hdri_asset_id"] = hdri["asset_id"]
    world["moblend_hdri_sha256"] = digest


def configure_scene(scene, sc: dict, args: dict) -> None:
    scene.frame_start = int(sc["frame_start"])
    scene.frame_end = int(sc["frame_end"])
    scene.frame_current = int(sc["frame_start"])
    scene.render.fps = int(sc["fps"])
    scene.render.resolution_x = int(sc["resolution"][0])
    scene.render.resolution_y = int(sc["resolution"][1])
    scene.render.resolution_percentage = 100
    scene.render.engine = sc.get("engine", "CYCLES")
    if scene.render.engine == "BLENDER_EEVEE":
        scene.eevee.taa_render_samples = int(sc["samples"])
        scene.eevee.time_limit = 0
    else:
        scene.cycles.device = "CPU"
        scene.cycles.samples = int(sc["samples"])
        scene.cycles.use_denoising = False
    film_transparent = bool(sc.get("film_transparent", False))
    scene.render.film_transparent = film_transparent
    scene.render.image_settings.file_format = "PNG"
    scene.render.image_settings.color_mode = "RGBA" if film_transparent else "RGB"
    scene.view_settings.view_transform = "Standard"
    configure_world(scene, sc, args)


def render_settings(scene) -> dict:
    engine = scene.render.engine
    settings = {"engine": engine}
    if engine == "BLENDER_EEVEE":
        import gpu

        settings["samples"] = scene.eevee.taa_render_samples
        settings["gpu_backend"] = gpu.platform.backend_type_get()
        settings["gpu_renderer"] = gpu.platform.renderer_get()
        settings["gpu_version"] = gpu.platform.version_get()
    else:
        settings["samples"] = scene.cycles.samples
        settings["device"] = scene.cycles.device
    return settings


def write_render_settings(settings: dict, path: Path) -> None:
    pending = path.with_suffix(".pending")
    pending.write_text(json.dumps(settings) + "\n", encoding="utf-8")
    pending.replace(path)


def iter_action_fcurves(action, slot=None):
    """Yield FCurves from legacy or layered (Blender 5+) actions."""
    if hasattr(action, "fcurves") and action.fcurves:
        for fc in action.fcurves:
            yield fc
        return
    for layer in getattr(action, "layers", []) or []:
        for strip in getattr(layer, "strips", []) or []:
            for bag in getattr(strip, "channelbags", []) or []:
                if slot is not None and bag.slot_handle != slot.handle:
                    continue
                for fc in getattr(bag, "fcurves", []) or []:
                    yield fc


def apply_animation(tracks: list, targets: dict) -> None:
    for track in tracks:
        obj = targets[track["target_id"]]
        if obj is None:
            raise RuntimeError(f"missing animation target {track['target_id']}")
        prop = track["property"]
        interp = track.get("interpolation") or "linear"
        owner = obj
        data_path = "rotation_euler" if prop == "rotation_euler_deg" else prop
        socket = None
        if prop.startswith("material."):
            mat = obj.data.materials[0]
            bsdf = next(n for n in mat.node_tree.nodes if n.type == "BSDF_PRINCIPLED")
            socket_name = "Base Color" if prop == "material.base_color" else "Roughness"
            socket = bsdf.inputs[socket_name]
            owner = mat.node_tree
            data_path = socket.path_from_id("default_value")
        for key in track["keys"]:
            frame = int(key["frame"])
            value = key["value"]
            if prop == "location":
                obj.location = value
                obj.keyframe_insert(data_path="location", frame=frame)
            elif prop == "rotation_euler_deg":
                obj.rotation_euler = [math.radians(v) for v in value]
                obj.keyframe_insert(data_path="rotation_euler", frame=frame)
            elif prop == "scale":
                obj.scale = value
                obj.keyframe_insert(data_path="scale", frame=frame)
            elif prop == "material.base_color":
                socket.default_value = srgb_hex_to_linear(value)
                socket.keyframe_insert("default_value", frame=frame)
            elif prop == "material.roughness":
                socket.default_value = float(value)
                socket.keyframe_insert("default_value", frame=frame)
            else:
                raise RuntimeError(f"unsupported anim property {prop}")
        # Interpolation: Blender 5.x layered actions expose fcurves via channelbags.
        animation = owner.animation_data
        if animation and animation.action:
            for fc in iter_action_fcurves(animation.action, getattr(animation, "action_slot", None)):
                if fc.data_path != data_path:
                    continue
                for kp in fc.keyframe_points:
                    if interp == "step":
                        kp.interpolation = "CONSTANT"
                    elif interp == "ease_in_out":
                        kp.interpolation = "BEZIER"
                        kp.handle_left_type = "AUTO_CLAMPED"
                        kp.handle_right_type = "AUTO_CLAMPED"
                    else:
                        kp.interpolation = "LINEAR"


def png_ok(path: Path, w: int, h: int) -> None:
    data = path.read_bytes()
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        raise RuntimeError("not png")
    pw, ph = struct.unpack(">II", data[16:24])
    if pw != w or ph != h:
        raise RuntimeError(f"size {pw}x{ph}")
    if path.stat().st_size < 64:
        raise RuntimeError("empty png")


def main() -> None:
    argv = sys.argv
    argv = argv[argv.index("--") + 1 :] if "--" in argv else []
    # Expected: --data scene_data.json --out-dir DIR [--render-frame N]
    args = {}
    i = 0
    while i < len(argv):
        if argv[i].startswith("--") and i + 1 < len(argv):
            args[argv[i][2:].replace("-", "_")] = argv[i + 1]
            i += 2
        else:
            i += 1

    job_dir = Path(args.get("out_dir", ".")).resolve()
    data_path = Path(args.get("data", job_dir / DATA_NAME)).resolve()
    data = json.loads(data_path.read_text())
    font_path = Path(args.get("font", job_dir / "fonts" / "DejaVuSans.ttf"))
    pack_blend = Path(args.get("pack", job_dir / "base.blend"))

    # Start from opened pack if provided as blend file on CLI; still clear extras carefully.
    # Runner opens base.blend then runs this script — keep pack objects only as asset source.
    # Rebuild scene empty then load assets from pack path.
    clear_to_empty()
    scene = bpy.context.scene
    configure_scene(scene, data["scene"], args)
    cam = data["camera"]
    targets = {cam["id"]: ensure_camera(scene, cam)}
    for light in data.get("lights") or []:
        targets[light["id"]] = ensure_light(light)

    for obj_spec in data["objects"]:
        otype = obj_spec["type"]
        if otype == "text":
            obj = make_text(obj_spec, font_path)
        elif otype == "form":
            obj = make_form(obj_spec["form"], obj_spec["id"])
        elif otype == "asset":
            obj = load_asset(
                obj_spec["asset_id"],
                obj_spec["id"],
                pack_blend,
                obj_spec.get("params") or {},
            )
        else:
            raise RuntimeError(f"bad type {otype}")
        targets[obj_spec["id"]] = obj
        apply_transform(obj, obj_spec)
        if obj_spec.get("material"):
            assign_material(obj, obj_spec["material"], obj_spec["id"] + "Mat")

    for group in data.get("groups") or []:
        pivot = bpy.data.objects.new(group["id"], None)
        bpy.context.collection.objects.link(pivot)
        targets[group["id"]] = pivot
        apply_transform(pivot, group)
        for member in group["members"]:
            obj = targets[member]
            obj.parent = pivot
            obj.matrix_parent_inverse = Matrix.Identity(4)

    apply_animation(data.get("animation") or [], targets)

    mode = args.get("mode", "preview")
    if mode == "render":
        if scene.render.engine == "BLENDER_EEVEE":
            import gpu
            gpu.init()
        settings = render_settings(scene)
        if "expected_settings" in args and settings != json.loads(args["expected_settings"]):
            raise RuntimeError("effective Blender render settings changed")
        stage = Path(args["render_stage"])
        write_render_settings(settings, stage / "render_settings.json")
        pending_blend = job_dir / f"{stage.name}.blend"
        bpy.context.preferences.filepaths.save_version = 0
        bpy.ops.wm.save_as_mainfile(filepath=str(pending_blend))
        pending_blend.replace(job_dir / "scene.blend")
    else:
        bpy.ops.wm.save_as_mainfile(filepath=str(job_dir / "scene.blend"))
    blend_out = job_dir / "scene.blend"
    w = int(data["scene"]["resolution"][0])
    h = int(data["scene"]["resolution"][1])
    if mode == "render":
        start = int(data["scene"]["frame_start"])
        end = int(data["scene"]["frame_end"])
        skip = set(json.loads(args.get("skip_frames", "[]")))
        written = []
        for frame in range(start, end + 1):
            if frame in skip:
                continue
            scene.frame_set(frame)
            png = stage / f"frame_{frame:04d}.png"
            pending = stage / "frame.pending.png"
            scene.render.filepath = str(pending)
            bpy.ops.render.render(write_still=True)
            png_ok(pending, w, h)
            with pending.open("rb") as fp:
                os.fsync(fp.fileno())
            pending.replace(png)
            written.append(str(png))
        print(
            "APPLY_OK "
            + json.dumps({"blend": str(blend_out), "mode": "render", "frames": written})
        )
    else:
        frame = int(args.get("render_frame", data["scene"]["frame_start"]))
        scene.frame_set(frame)
        png = job_dir / "preview.png"
        scene.render.filepath = str(png)
        bpy.ops.render.render(write_still=True)
        png_ok(png, w, h)
        print(
            "APPLY_OK "
            + json.dumps({"blend": str(blend_out), "png": str(png), "frame": frame, "mode": "preview"})
        )

        write_render_settings(render_settings(scene), job_dir / "render_settings.json")


if __name__ == "__main__":
    main()
