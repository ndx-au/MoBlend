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
        uv = mesh.uv_layers.new(name="UVMap", do_init=False)
        for corner, coords in zip(uv.uv, ((0, 0), (1, 0), (1, 1), (0, 1)), strict=True):
            corner.vector = coords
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


def configure_world(scene, sc: dict, args: dict, resolved_resources: dict | None = None, resource_map: dict | None = None) -> None:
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

    resource_uuid = hdri.get("resource_uuid")
    if resource_uuid:
        binding = f"/scene/world_hdri/resource_uuid {resource_uuid}"
    else:
        binding = f"/scene/world_hdri/asset_id {hdri['asset_id']}"
    try:
        if resource_uuid:
            rmeta = (resolved_resources or {}).get(resource_uuid) or {}
            rpaths = (resource_map or {}).get(resource_uuid) or {}
            files = {f["role"]: f for f in rmeta.get("files", [])}
            role = "hdri" if "hdri" in files else "primary"
            if role not in rpaths:
                raise RuntimeError("missing hdri or primary payload")
            path = Path(rpaths[role])
            expected_sha = files.get(role, {}).get("sha256")
            if not expected_sha:
                raise RuntimeError(f"missing resolved SHA-256 for {role} payload")
        else:
            path = Path(args["world_hdri"])
            expected_sha = args["world_hdri_sha256"]
            role = "catalogue"
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        if digest != expected_sha:
            raise RuntimeError(f"{role} payload SHA-256 mismatch")
        image = bpy.data.images.load(str(path), check_existing=False)
        if not all(image.size):
            raise RuntimeError(f"Blender could not decode {role} payload {path.name}")
        image.pack()
        if image.packed_file is None:
            raise RuntimeError(f"Blender could not pack {role} payload")
        if hashlib.sha256(image.packed_file.data).hexdigest() != digest:
            raise RuntimeError(f"packed {role} payload SHA-256 mismatch")
    except (KeyError, OSError, RuntimeError) as exc:
        raise RuntimeError(f"world setup failed for {binding}: {exc}") from exc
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
    if resource_uuid:
        world["moblend_hdri_resource_uuid"] = resource_uuid
    else:
        world["moblend_hdri_asset_id"] = hdri["asset_id"]
    world["moblend_hdri_sha256"] = digest


def configure_scene(scene, sc: dict, args: dict, resolved_resources: dict | None = None, resource_map: dict | None = None) -> None:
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
    configure_world(scene, sc, args, resolved_resources, resource_map)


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


_RES_DATA_CACHE: dict[str, tuple[str, object]] = {}
_RES_MAT_CACHE: dict[str, bpy.types.Material] = {}


def append_resource_datablock(ruuid, fpath, names, requested):
    with bpy.data.libraries.load(str(fpath), link=False) as (source, dest):
        available = getattr(source, names)
        if requested and requested not in available:
            raise RuntimeError(f"resource {ruuid}: missing Blender datablock {requested!r} in {names}")
        if not available:
            raise RuntimeError(f"resource {ruuid}: no Blender datablocks in {names}")
        target = requested or available[0]
        setattr(dest, names, [target])
    datablock = getattr(dest, names)[0]
    if datablock is None:
        raise RuntimeError(f"resource {ruuid}: unable to append Blender datablock {target!r} in {names}")
    return datablock


def pack_resource_images(ruuid, before, paths, primary):
    allowed = {Path(p).resolve() for p in paths.values()}
    for img in bpy.data.images:
        if img in before or img.packed_file or img.source != "FILE":
            continue
        source = Path(bpy.path.abspath(img.filepath, start=str(primary.parent))).resolve()
        if source not in allowed:
            raise RuntimeError(f"resource {ruuid}: image {img.name!r} requires a declared companion payload")
        img.pack()
        if img.packed_file is None:
            raise RuntimeError(f"resource {ruuid}: unable to pack image {img.name!r}")


def load_resource_object(ruuid: str, name: str, resolved_resources: dict, resource_map: dict) -> bpy.types.Object:
    if ruuid in _RES_DATA_CACHE:
        kind, payload = _RES_DATA_CACHE[ruuid]
        if kind == "mesh":
            obj = bpy.data.objects.new(name, payload)
            bpy.context.collection.objects.link(obj)
            return obj
        if kind == "collection":
            obj = bpy.data.objects.new(name, None)
            obj.instance_type = "COLLECTION"
            obj.instance_collection = payload
            bpy.context.collection.objects.link(obj)
            return obj

    rmeta = resolved_resources.get(ruuid)
    rpaths = resource_map.get(ruuid)
    if not rmeta or not rpaths:
        raise RuntimeError(f"unresolved resource_uuid {ruuid}")
    primary_file = next((f for f in rmeta.get("files", []) if f["role"] == "primary"), None)
    if primary_file is None:
        raise RuntimeError(f"resource {ruuid} missing primary file")
    fpath = Path(rpaths["primary"])
    fmt = primary_file["format"].lower()

    images_before = set(bpy.data.images)
    if fmt == "blend":
        b_bind = (rmeta.get("bindings") or {}).get("blender") or {}
        db_type = b_bind.get("datablock_type") or ("collection" if rmeta.get("asset_type") == "collection" else "object")
        db_name = b_bind.get("datablock_name") or ""
        if db_type == "collection":
            col = append_resource_datablock(ruuid, fpath, "collections", db_name)
            pack_resource_images(ruuid, images_before, rpaths, fpath)
            _RES_DATA_CACHE[ruuid] = ("collection", col)
            obj = bpy.data.objects.new(name, None)
            obj.instance_type = "COLLECTION"
            obj.instance_collection = col
            bpy.context.collection.objects.link(obj)
            return obj
        if db_type != "object":
            raise RuntimeError(f"resource {ruuid}: unsupported Blender placement datablock type {db_type!r}")
        obj = append_resource_datablock(ruuid, fpath, "objects", db_name)
        pack_resource_images(ruuid, images_before, rpaths, fpath)
        if obj.name not in bpy.context.collection.objects:
            bpy.context.collection.objects.link(obj)
        obj.name = name
        if obj.data is not None:
            _RES_DATA_CACHE[ruuid] = ("mesh", obj.data)
        return obj

    if fmt in ("glb", "gltf"):
        before = set(bpy.data.objects)
        result = bpy.ops.import_scene.gltf(filepath=str(fpath))
        if result != {"FINISHED"}:
            raise RuntimeError(f"resource {ruuid}: glTF import did not finish")
        added = [o for o in bpy.data.objects if o not in before]
        if len(added) != 1 or added[0].type != "MESH" or added[0].parent is not None:
            raise RuntimeError(f"resource {ruuid}: unsupported glTF model; expected one standalone mesh object")
        pack_resource_images(ruuid, images_before, rpaths, fpath)
        obj = added[0]
        obj.name = name
        _RES_DATA_CACHE[ruuid] = ("mesh", obj.data)
        return obj

    raise RuntimeError(f"resource {ruuid}: unsupported object format {fmt}")


def load_resource_material(ruuid: str, resolved_resources: dict, resource_map: dict) -> bpy.types.Material:
    if ruuid in _RES_MAT_CACHE:
        return _RES_MAT_CACHE[ruuid]
    rmeta = resolved_resources.get(ruuid)
    rpaths = resource_map.get(ruuid)
    if not rmeta or not rpaths:
        raise RuntimeError(f"unresolved material_resource_uuid {ruuid}")

    if rmeta.get("asset_type") == "material" and "primary" in rpaths:
        fpath = Path(rpaths["primary"])
        b_bind = (rmeta.get("bindings") or {}).get("blender") or {}
        db_name = b_bind.get("datablock_name") or ""
        images_before = set(bpy.data.images)
        mat = append_resource_datablock(ruuid, fpath, "materials", db_name)
        pack_resource_images(ruuid, images_before, rpaths, fpath)
        _RES_MAT_CACHE[ruuid] = mat
        return mat

    # texture_set: wire PBR channels into Principled BSDF
    mat = bpy.data.materials.new(f"ResMat_{ruuid[:8]}")
    mat.use_nodes = True
    nodes = mat.node_tree.nodes
    links = mat.node_tree.links
    nodes.clear()
    out = nodes.new("ShaderNodeOutputMaterial")
    bsdf = nodes.new("ShaderNodeBsdfPrincipled")
    links.new(bsdf.outputs["BSDF"], out.inputs["Surface"])

    def add_tex(role: str, colorspace: str):
        p = rpaths.get(role)
        if not p:
            return None
        img = bpy.data.images.load(str(p), check_existing=False)
        img.colorspace_settings.name = colorspace
        img.pack()
        tex = nodes.new("ShaderNodeTexImage")
        tex.image = img
        return tex

    if tex := add_tex("texture_albedo", "sRGB"):
        links.new(tex.outputs["Color"], bsdf.inputs["Base Color"])
    if tex := add_tex("texture_roughness", "Non-Color"):
        links.new(tex.outputs["Color"], bsdf.inputs["Roughness"])
    if tex := add_tex("texture_metallic", "Non-Color"):
        links.new(tex.outputs["Color"], bsdf.inputs["Metallic"])
    if tex := add_tex("texture_normal", "Non-Color"):
        nmap = nodes.new("ShaderNodeNormalMap")
        nmap.space = "TANGENT"
        links.new(tex.outputs["Color"], nmap.inputs["Color"])
        links.new(nmap.outputs["Normal"], bsdf.inputs["Normal"])

    _RES_MAT_CACHE[ruuid] = mat
    return mat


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

    resolved_resources = data.get("resolved_resources") or {}
    resource_map = json.loads(Path(args["resource_map"]).read_text()) if args.get("resource_map") else {}
    _RES_DATA_CACHE.clear()
    _RES_MAT_CACHE.clear()

    # Start from opened pack if provided as blend file on CLI; still clear extras carefully.
    # Runner opens base.blend then runs this script — keep pack objects only as asset source.
    # Rebuild scene empty then load assets from pack path.
    clear_to_empty()
    scene = bpy.context.scene
    configure_scene(scene, data["scene"], args, resolved_resources, resource_map)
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
        elif otype == "resource":
            obj = load_resource_object(
                obj_spec["resource_uuid"],
                obj_spec["id"],
                resolved_resources,
                resource_map,
            )
        else:
            raise RuntimeError(f"bad type {otype}")
        targets[obj_spec["id"]] = obj
        apply_transform(obj, obj_spec)
        if mat_uuid := obj_spec.get("material_resource_uuid"):
            if resolved_resources[mat_uuid]["asset_type"] == "texture_set":
                if obj.type != "MESH" or not obj.data.uv_layers.active:
                    raise RuntimeError(
                        f"object {obj_spec['id']!r}: texture set {mat_uuid} needs a mesh with an active UV layer"
                    )
            mat = load_resource_material(mat_uuid, resolved_resources, resource_map)
            if obj.data is None or not hasattr(obj.data, "materials"):
                raise RuntimeError(f"object {obj_spec['id']!r}: cannot assign material resource {mat_uuid}")
            if not obj.material_slots:
                obj.data.materials.append(None)
            slot = obj.material_slots[0]
            slot.link = "OBJECT"
            slot.material = mat
        elif obj_spec.get("material") and otype != "resource":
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
