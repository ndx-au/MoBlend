#!/usr/bin/env python3
"""Compare the installed CLI and its exported Draft 2020-12 resource schemas."""

import copy
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile

from jsonschema import Draft202012Validator

cli = Path(sys.argv[1]).resolve()
kinds = ("scene", "module", "project", "resdef")
validators = {}
for kind in kinds:
    schema = json.loads(subprocess.check_output([cli, "schema", kind]))
    Draft202012Validator.check_schema(schema)
    validators[kind] = Draft202012Validator(schema)

MESH = "11111111-1111-4111-8111-111111111111"
SURFACE = "22222222-2222-4222-8222-222222222222"
WORLD = "33333333-3333-4333-8333-333333333333"
UNKNOWN = "44444444-4444-4444-8444-444444444444"


def write(path, value):
    path.write_text(json.dumps(value))


def call(*args, success=True, env=None, label=None, timeout=None, diagnostic=None):
    result = subprocess.run([cli, *args], capture_output=True, text=True, env=env, timeout=timeout)
    if (result.returncode == 0) != success:
        raise AssertionError(f"{args}: {result.returncode}\n{result.stdout}\n{result.stderr}")
    if diagnostic is not None and diagnostic not in result.stdout + result.stderr:
        raise AssertionError(f"{args}: missing diagnostic {diagnostic!r}\n{result.stdout}\n{result.stderr}")
    print(f"{label or ' '.join(str(arg) for arg in args)} => {result.returncode}")
    return result.stdout


def schema_expect(kind, document, valid):
    errors = [error.message for error in validators[kind].iter_errors(document)]
    if bool(errors) == valid:
        raise AssertionError(f"{kind}: expected valid={valid}, got {errors}: {document}")


def parity(kind, path, document, valid, *args):
    write(path, document)
    schema_expect(kind, document, valid)
    return call(*args, success=valid)


def exact_binding_fields(kind, path, document, parent, field, *args):
    """Exercise replacement, conflicting spellings and unrelated keys."""
    bad_field = field.title()
    for key, keep_original in ((bad_field, False), (bad_field, True), ("not_a_binding/~", True)):
        updated = copy.deepcopy(document)
        obj = updated
        for part in parent:
            obj = obj[part]
        obj[key] = obj[field] if keep_original else obj.pop(field)
        stdout = parity(kind, path, updated, False, *args)
        diagnostics = json.loads(stdout)["diagnostics"]
        pointer = "".join(
            "/" + str(part).replace("~", "~0").replace("/", "~1") for part in (*parent, key)
        )
        assert len(diagnostics) == 1
        assert diagnostics[0]["code"] == "SPEC_UNKNOWN_FIELD" and diagnostics[0]["stage"] == "schema"
        assert diagnostics[0]["pointer"] == pointer and diagnostics[0]["source"] == path.name
    write(path, document)


with tempfile.TemporaryDirectory(prefix="moblend-resource-contract-") as temp:
    work = Path(temp)
    project = work / "project"
    project.mkdir()
    library = work / "library"
    library.mkdir()
    roots = []
    for name, uuid, asset_type, role, fmt in (
        ("mesh", MESH, "mesh", "primary", "glb"),
        ("surface", SURFACE, "texture_set", "texture_albedo", "png"),
        ("world", WORLD, "hdri", "hdri", "hdr"),
    ):
        payload = library / f"{name}.{fmt}"
        data = ("syntax fixture: " + name).encode()
        payload.write_bytes(data)
        sidecar = library / f"{name}.res.json"
        definition = {
            "resdef_version": "1.0.0", "id": uuid, "kind": "asset",
            "name": name, "asset_type": asset_type, "files": [{
                "role": role, "format": fmt, "path": payload.name,
                "sha256": hashlib.sha256(data).hexdigest(), "size_bytes": len(data),
            }],
        }
        parity("resdef", sidecar, definition, True, "resdef", "validate", sidecar, "--verify-hashes")
        for key, value in (("path", ""), ("role", None), ("size_bytes", -1), ("size_bytes", None), ("sha256", "malformed"), ("sha256", None)):
            bad = copy.deepcopy(definition)
            bad["files"][0][key] = value
            parity("resdef", sidecar, bad, False, "resdef", "validate", sidecar)
        write(sidecar, definition)
        roots.append(f"../library/{sidecar.name}")

    pack_path = library / "pack.res.json"
    pack = {"resdef_version": "1.0.0", "id": UNKNOWN, "kind": "pack", "name": "Mesh pack"}
    for uuid in ({}, {"uuid": MESH}, {"uuid": ""}, {"uuid": None}, {"uuid": "invalid"}):
        document = {**pack, "children": [{"path": "mesh.res.json", **uuid}]}
        parity("resdef", pack_path, document, not uuid or uuid == {"uuid": MESH},
               "resdef", "validate", pack_path, "--verify-hashes")

    def resource_parity(path, doc, valid, pointer=None):
        stdout = parity("resdef", path, doc, valid, "resdef", "validate", path,
                        "--verify-hashes", "--json")
        if not valid:
            diagnostic = json.loads(stdout)["diagnostics"][0]
            assert diagnostic["stage"] == "schema" and diagnostic["pointer"] == pointer
            assert diagnostic["source"] == str(path)

    resource_parity(pack_path, pack, True)
    resource_parity(pack_path, {**pack, "children": [], "asset_type": "collection"}, True)
    resource_parity(pack_path, {**pack, "children": None}, False, "/children")
    resource_parity(pack_path, {**pack, "asset_type": "invalid"}, False, "/asset_type")
    resource_parity(pack_path, {**pack, "NAME": pack["name"]}, False, "/NAME")
    resource_parity(pack_path, {**pack, "unknown/~key": ""}, False, "/unknown~1~0key")

    mesh_path = library / "mesh.res.json"
    mesh = json.loads(mesh_path.read_text())
    resource_parity(mesh_path, {
        **mesh, "name": "日" * 256,
        "spatial": {"dimensions_m": [1, 2, 3], "up_axis": "Z", "origin": "base_center"},
        "provenance": {"license": {}, "pricing": {"model": "free", "amount": 0}},
        "technical": {"poly_count": 12.0, "lod_levels": 0},
        "bindings": {"blender": {"datablock_type": "object", "link_mode": "append"}, "Blender": {"link_mode": "ignored"}, "other": None},
        "extras": {"provider": {"note": None}}, "extensions": {"arbitrary": [None]},
    }, True)
    for key, value, pointer in (
        ("provenance", None, "/provenance"),
        ("provenance", {"pricing": {"amount": -0.5}}, "/provenance/pricing/amount"),
        ("provenance", {"license": {"attribution_required": None}}, "/provenance/license/attribution_required"),
        ("spatial", {"dimensions_m": [1, 2]}, "/spatial/dimensions_m"),
        ("spatial", {"bounds_min": [1, 2, 3, 4]}, "/spatial/bounds_min"),
        ("spatial", {"bounds_max": [1, None, 3]}, "/spatial/bounds_max/1"),
        ("spatial", {"up_axis": "X"}, "/spatial/up_axis"),
        ("technical", {"poly_count": 0.5}, "/technical/poly_count"),
        ("technical", {"poly_count": -1}, "/technical/poly_count"),
        ("technical", {"typo": True}, "/technical/typo"),
        ("bindings", {"blender": {"link_mode": "auto"}}, "/bindings/blender/link_mode"),
        ("dependencies", [{"path": "world.res.json"}], "/dependencies/0/uuid"),
        ("files", [], "/files"),
        ("files", [None], "/files/0"),
        ("tags", [""], "/tags/0"),
        ("name", "日" * 257, "/name"),
        ("extras", None, "/extras"),
    ):
        resource_parity(mesh_path, {**mesh, key: value}, False, pointer)
    write(mesh_path, mesh)

    approval = ("--asset-dir", library)
    scene = {
        "schema_version": "1.0.0", "asset_pack_version": "0.1.0", "resources": roots,
        "scene": {"frame_start": 1, "frame_end": 1, "fps": 24, "resolution": [64, 64], "samples": 1,
                  "world_hdri": {"resource_uuid": WORLD, "strength": 1, "rotation_deg": 15}},
        "camera": {"id": "camera", "location": [0, -5, 2], "rotation_euler_deg": [75, 0, 0]},
        "objects": [
            {"id": "mesh", "type": "resource", "resource_uuid": MESH, "material_resource_uuid": SURFACE},
            {"id": "copy", "type": "resource", "resource_uuid": MESH},
        ],
    }
    scene_path = project / "scene.json"
    parity("scene", scene_path, scene, True, "validate", scene_path, "--json", *approval)
    for pointer, value in (
        (("resources",), [None]),
        (("resources",), None),
        (("resources",), [" "]),
        (("scene", "world_hdri"), {"asset_id": "quarry_04_puresky", "resource_uuid": WORLD}),
        (("scene", "world_hdri"), {"resource_uuid": None}),
        (("objects", 0, "resource_uuid"), "malformed"),
        (("objects", 0, "material_resource_uuid"), ""),
    ):
        bad = copy.deepcopy(scene)
        field = bad
        for key in pointer[:-1]:
            field = field[key]
        field[pointer[-1]] = value
        parity("scene", scene_path, bad, False, "validate", scene_path, "--json", *approval)
    scene_validation = ("validate", scene_path, "--json", *approval)
    for parent, field in (
        ((), "resources"),
        (("objects", 0), "material_resource_uuid"),
        (("objects", 0), "resource_uuid"),
        (("scene", "world_hdri"), "resource_uuid"),
        (("scene",), "world_hdri"),
    ):
        exact_binding_fields("scene", scene_path, scene, parent, field, *scene_validation)
    write(scene_path, scene)

    entry = {
        **{key: scene[key] for key in ("schema_version", "asset_pack_version", "scene", "camera", "objects")},
        "module_version": "1.0.0", "kind": "entry", "namespace": "left",
    }
    sibling = {**copy.deepcopy(entry), "namespace": "right"}
    left, right = project / "left.json", project / "right.json"
    write(left, entry)
    write(right, sibling)
    manifest = {
        "project_version": "1.0.0", "kind": "project", "entry": "left", "resources": roots,
        "modules": [{"id": p, "path": f"{p}.json"} for p in ("left", "right")],
        "shots": [{"id": p, "entry": p} for p in ("left", "right")],
    }
    manifest_path = project / "project.json"
    all_shots = ("validate", manifest_path, "--json", "--all-shots")
    parity("project", manifest_path, manifest, True, *all_shots, *approval)
    for malformed in ("../library", [""], None):
        parity("project", manifest_path, {**manifest, "resources": malformed}, False, *all_shots, *approval)
    exact_binding_fields("project", manifest_path, manifest, (), "resources", *all_shots, *approval)
    write(manifest_path, manifest)
    for shot in ("left", "right"):
        call("validate", manifest_path, "--json", "--shot", shot, *approval)

    definition_reads = (
        ("validate", scene_path, "--json", *approval),
        ("validate", manifest_path, "--shot", "left", "--json", *approval),
        ("compile", manifest_path, "--shot", "left", "--out", work / "input-control", *approval),
        ("resdef", "validate", mesh_path, "--verify-hashes", "--json"),
        ("resdef", "inspect", mesh_path, "--json"),
    )
    for command in definition_reads:
        call(*command, timeout=2)
    mesh_path.unlink()
    mesh_path.mkdir()
    for command in definition_reads:
        call(*command, success=False, timeout=2, diagnostic=str(mesh_path))
    mesh_path.rmdir()
    if hasattr(os, "mkfifo"):
        os.mkfifo(mesh_path)
        for command in definition_reads:
            call(*command, success=False, timeout=2, diagnostic=str(mesh_path))
        mesh_path.unlink()
    write(mesh_path, mesh)
    for command in definition_reads:
        call(*command, timeout=2)
    call("validate", manifest_path, "--shot", "right", "--json", *approval, timeout=2)

    second_library = work / "second-library"
    second_library.mkdir()
    for suffix in ("res.json", "png"):
        shutil.copyfile(library / f"surface.{suffix}", second_library / f"surface.{suffix}")
    split_roots = [root.replace("../library/surface", "../second-library/surface") for root in roots]
    write(manifest_path, {**manifest, "resources": split_roots})
    two_approvals = (*approval, f"--asset-dir={second_library}")
    for command, flags in (
        ("validate", ("--shot", "left", "--json", *two_approvals)),
        ("compile", ("--shot", "left", "--out", work / "option-controls", *two_approvals)),
        ("inspect", ("--json",)),
    ):
        call(command, *flags, manifest_path)
        call(command, manifest_path, *flags)
    for command, flags in (
        ("validate", ("--shot", "left", "--json")),
        ("compile", ("--shot", "left", "--out", work / "option-controls")),
    ):
        for incomplete in (approval, ("--asset-dir", second_library)):
            call(command, manifest_path, *flags, *incomplete, success=False, diagnostic="RESDEF_PATH_ESCAPE")
    write(manifest_path, manifest)

    missing_path = work / "unreadable-option-input.json"
    unused_output = work / "uncreated-option-output"
    for command, flags in (
        ("validate", ("--json",)),
        ("compile", ("--out", unused_output)),
        ("inspect", ()),
    ):
        call(command, missing_path, *flags, "--definitely-unknown", success=False,
             diagnostic='unknown option "--definitely-unknown"')
    for command in ("validate", "compile"):
        call(command, missing_path, "--shot", "left", "--shot=right", success=False,
             diagnostic='duplicate option "--shot"')
        call(command, missing_path, "--shot", "--asset-dir", library, success=False,
             diagnostic="--shot requires a value")
        call(command, missing_path, "--asset-dir", "--shot", "left", success=False,
             diagnostic="--asset-dir requires a value")
    call("validate", missing_path, "--shot", "left", "--all-shots", success=False,
         diagnostic="--shot and --all-shots are mutually exclusive")
    call("compile", missing_path, "--out", unused_output, "--out", work / "also-uncreated", success=False,
         diagnostic='duplicate option "--out"')
    for flags, diagnostic in ((["--json", "--json"], 'duplicate option "--json"'),
                              (["--json=true"], "--json does not take a value")):
        call("inspect", missing_path, *flags, success=False, diagnostic=diagnostic)
    assert not unused_output.exists() and not (work / "also-uncreated").exists()

    schema_expect("module", entry, True)
    right_validation = ("validate", manifest_path, "--shot", "right", "--json", *approval)
    for validation in (right_validation, (*all_shots, *approval)):
        for parent, field in (
            (("objects", 0), "material_resource_uuid"),
            (("objects", 0), "resource_uuid"),
            (("scene", "world_hdri"), "resource_uuid"),
            (("scene",), "world_hdri"),
        ):
            exact_binding_fields("module", right, sibling, parent, field, *validation)

    # An imported module has its own authored resource fields and diagnostics.
    imported = {key: sibling[key] for key in ("module_version", "namespace", "objects")}
    imported = {**imported, "kind": "module", "namespace": "shared"}
    shared = project / "shared.json"
    importing = {**sibling, "imports": [{"alias": "shared", "module": "shared"}], "objects": []}
    with_import = {**manifest, "modules": [*manifest["modules"], {"id": "shared", "path": shared.name}]}
    write(right, importing)
    write(manifest_path, with_import)
    parity("module", shared, imported, True, *right_validation)
    for validation in (right_validation, (*all_shots, *approval)):
        exact_binding_fields("module", shared, imported, ("objects", 0), "material_resource_uuid", *validation)
    write(manifest_path, manifest)
    write(right, sibling)

    bad = copy.deepcopy(sibling)
    bad["scene"]["world_hdri"]["asset_id"] = "quarry_04_puresky"
    parity("module", right, bad, False, *all_shots, *approval)
    bad = copy.deepcopy(sibling)
    del bad["objects"][0]["resource_uuid"]
    parity("module", right, bad, False, *all_shots, *approval)
    write(right, sibling)

    def errors(*args):
        return json.loads(call(*args, success=False))["diagnostics"]

    missing = {**manifest, "resources": ["missing.res.json"]}
    write(manifest_path, missing)
    for selection in (("--all-shots",), ("--shot", "left")):
        ds = errors("validate", manifest_path, "--json", *selection)
        assert ds[0]["code"] == "RESDEF_FILE_MISSING" and ds[0]["source"].endswith("missing.res.json")
    write(manifest_path, manifest)
    for selection in (("--all-shots",), ("--shot", "left")):
        ds = errors("validate", manifest_path, "--json", *selection)
        assert ds[0]["code"] == "RESDEF_PATH_ESCAPE"

    for order in (False, True):
        bad = copy.deepcopy(sibling)
        bad["objects"][0]["material_resource_uuid"] = MESH
        bad["objects"].append({"id": "other", "type": "form", "form": "cube", "material_resource_uuid": MESH})
        if order:
            bad["objects"].reverse()
        write(right, bad)
        call("validate", manifest_path, "--shot", "left", *approval)
        ds = errors(*all_shots, *approval)
        indices = (0, 2)
        assert {d["pointer"] for d in ds} == {f"/objects/{i}/material_resource_uuid" for i in indices}
        assert all(d["code"] == "RESDEF_WRONG_TYPE" and d["source"] == "right.json" and "shot right" in d["hint"] for d in ds)
    bad = copy.deepcopy(sibling)
    bad["scene"]["world_hdri"]["resource_uuid"] = UNKNOWN
    write(right, bad)
    ds = errors(*all_shots, *approval)
    assert ds[0]["code"] == "RESDEF_UNKNOWN_UUID" and ds[0]["pointer"] == "/scene/world_hdri/resource_uuid"
    write(right, sibling)

    payload = library / "surface.png"
    good = payload.read_bytes()
    payload.write_bytes(b"x" + good[1:])
    ds = errors(*all_shots, *approval)
    assert ds[0]["code"] == "RESDEF_SHA256_MISMATCH" and ds[0]["pointer"] == "/files/0/sha256"
    assert ds[0]["source"].endswith("surface.res.json")
    sentinel = work / "sentinel"
    blender = work / "blender"
    blender.write_text(f"#!/bin/sh\ntouch '{sentinel}'\nexit 1\n")
    blender.chmod(0o755)
    for mode in ("preview", "render"):
        call(mode, manifest_path, "--shot", "left", "--blender", blender, *approval,
             success=False, env={**os.environ, "MOBLEND_BLENDER": str(blender)})
    assert not sentinel.exists()
    payload.write_bytes(good)

    for name, changes in (
        ("mesh", {"role": "companion"}),
        ("mesh", {"format": "png"}),
        ("surface", {"role": "texture_ao"}),
        ("surface", {"format": "glb"}),
        ("world", {"role": "thumbnail"}),
        ("world", {"format": "glb"}),
    ):
        sidecar = library / f"{name}.res.json"
        original = json.loads(sidecar.read_text())
        malformed = copy.deepcopy(original)
        malformed["files"][0].update(changes)
        # The sidecar syntax remains valid for other consumers.
        parity("resdef", sidecar, malformed, True, "resdef", "validate", sidecar, "--verify-hashes")
        for input_path, selection in (
            (scene_path, ()),
            (manifest_path, ("--shot", "left")),
            (manifest_path, ("--all-shots",)),
        ):
            ds = errors("validate", input_path, "--json", *selection, *approval)
            assert all(d["code"] == "RESDEF_BINDING_PAYLOAD" and sidecar.name in d["message"] for d in ds)
            expected_field = {"mesh": "/resource_uuid", "surface": "/material_resource_uuid",
                              "world": "/world_hdri/resource_uuid"}[name]
            assert all(d["pointer"].endswith(expected_field) for d in ds)
        for mode in ("preview", "render"):
            call(mode, manifest_path, "--shot", "left", "--blender", blender, *approval,
                 "--out", work / "jobs", success=False)
        assert not sentinel.exists()
        write(sidecar, original)

    # Preserve the documented HDRI fallback and non-runtime companion metadata.
    sidecar = library / "world.res.json"
    original = json.loads(sidecar.read_text())
    fallback = {**original, "files": [
        {**original["files"][0], "role": "primary"},
        {**original["files"][0], "role": "companion", "format": "vendor-data"},
    ]}
    write(sidecar, fallback)
    call("validate", scene_path, "--json", *approval)
    write(sidecar, original)

    relocated = work / "relocated"
    relocated.mkdir()
    shutil.copytree(project, relocated / "project")
    shutil.copytree(library, relocated / "library")
    def compile_data(base, output):
        lines = call("compile", base / "project/project.json", "--shot", "left",
                     "--asset-dir", base / "library", "--out", output).splitlines()
        data_path = next(Path(line.removeprefix("wrote ")) for line in lines if line.endswith("/scene_data.json"))
        return data_path.read_bytes()

    compiled = compile_data(work, work / "compile")
    assert compiled == compile_data(relocated, relocated / "compile")
    changed = copy.deepcopy(entry)
    changed["scene"]["world_hdri"]["rotation_deg"] += 1
    write(relocated / "project/left.json", changed)
    assert compiled != compile_data(relocated, relocated / "changed")
    print("resource contract, per-shot diagnostics, pre-Blender rejection and deterministic relocation passed")
