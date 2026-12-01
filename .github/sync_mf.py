import ast, hashlib, json, re, shutil, stat, struct, subprocess, sys, zipfile
from pathlib import Path, PurePosixPath
from collections import Counter

root=Path.cwd()
asset=Path(sys.argv[1])
expected="0ae360c190bf72436c5e7ff0495dd93b6f2c3340ddc637858b5f3a339f35f9b5"
sha=lambda b:hashlib.sha256(b).hexdigest()
assert asset.stat().st_size==30420619 and sha(asset.read_bytes())==expected,"Release asset identity mismatch"
def put(name,data):
    p=root/name
    p.parent.mkdir(parents=True,exist_ok=True)
    p.write_bytes(data)
def txt(name,s):put(name,s.encode("utf-8"))
def listfiles(prefix):return {p.relative_to(root).as_posix():p.read_bytes() for p in (root/prefix).rglob("*") if p.is_file()}
def member(info):
    s=info.filename.replace("\\","/")
    p=PurePosixPath(s)
    if p.is_absolute() or any(x in ("..",".git") or ":" in x or "\x00" in x for x in p.parts) or stat.S_ISLNK(info.external_attr>>16) or info.flag_bits&1:raise ValueError("Unsafe archive path: "+s)
    return p
with zipfile.ZipFile(asset) as z:
    assert len(z.infolist())<20000 and sum(i.file_size for i in z.infolist())<600_000_000
    assert z.testzip() is None
    entries={}
    folded=set()
    for i in z.infolist():
        p=member(i)
        if i.is_dir():continue
        assert str(p).casefold() not in folded,"Duplicate archive path "+str(p)
        folded.add(str(p).casefold());entries[p]=z.read(i)
roots=[p.parent for p in entries if p.name=="MF.exe" and p.parent/"fluent/bundle_manifest.json" in entries]
assert len(roots)==1,"Ambiguous distribution root "+str(roots)
prefix=roots[0]
assert all(p.is_relative_to(prefix) for p in entries),"Files outside distribution root"
files={p.relative_to(prefix).as_posix():b for p,b in entries.items()}
exe=files["MF.exe"]
off=struct.unpack_from("<I",exe,0x3c)[0]
assert exe[:2]==b"MZ" and exe[off:off+4]==b"PE\0\0" and struct.unpack_from("<H",exe,off+4)[0]==0x8664 and struct.unpack_from("<H",exe,off+24)[0]==0x20b
subsystem=struct.unpack_from("<H",exe,off+24+68)[0]
assert subsystem==2,"Expected Windows GUI executable"
manifest=json.loads(files["fluent/bundle_manifest.json"])
listed={"fluent/"+r["path"]:r for r in manifest["files"]}
assert len(listed)==len(manifest["files"]),"Duplicate manifest entries"
bad=[p for p,r in listed.items() if p not in files or len(files[p])!=r["bytes"] or sha(files[p])!=r["sha256"]]
newline_manifest=[]
other_manifest=[]
for p in bad:
    if p not in files:
        other_manifest.append({"path":p,"reason":"missing"})
        continue
    b=files[p];r=listed[p]
    lf=b.replace(b"\r\n",b"\n")
    variants=[lf,lf.replace(b"\n",b"\r\n")]
    if any(len(v)==r["bytes"] and sha(v)==r["sha256"] for v in variants):
        newline_manifest.append(p)
    else:
        other_manifest.append({"path":p,"actual_sha256":sha(b),"actual_bytes":len(b),"expected_sha256":r["sha256"],"expected_bytes":r["bytes"]})
print(json.dumps({"original_manifest_entries":len(listed),"exact":len(listed)-len(bad),"newline_only":len(newline_manifest),"other_mismatches":other_manifest},ensure_ascii=False),flush=True)
# Published ZIP is canonical. Preserve its original bytes and manifest; record
# manifest mismatches as distinct evidence rather than silently repairing it.
assert not any(x.get("reason")=="missing" for x in other_manifest),"Release missing listed runtime files"
existing=listfiles("fluent")
existing["MF.exe"]=(root/"MF.exe").read_bytes()
runtime={p:b for p,b in files.items() if p=="MF.exe" or p.startswith("fluent/")}
changed=sorted(p for p in existing.keys()&runtime.keys() if existing[p]!=runtime[p])
normalized=[p for p in changed if existing[p].replace(b"\r\n",b"\n")==runtime[p].replace(b"\r\n",b"\n")]
removed=sorted(existing.keys()-runtime.keys());added=sorted(runtime.keys()-existing.keys())
# Replace distribution using exact original bytes; retain separately uploaded source
# if release contains no source. Never delete independently supplied source/tests.
shutil.rmtree(root/"fluent")
for p,b in runtime.items():put(p,b)
source_in_zip=any(p.startswith("source/") for p in files)
if source_in_zip:
    assert "source/go.mod" in files and "source/main_windows.go" in files
    shutil.rmtree(root/"source")
    for p,b in files.items():
        if p.startswith("source/"):put(p,b)
other={}
for p,b in files.items():
    if p in runtime or p.startswith("source/"):continue
    target="release_extras/"+p
    put(target,b);other[target]={"archive_path":p,"sha256":sha(b),"bytes":len(b)}
# A root-level duplicate of the exact source branding asset is not required.
dups=[]
for p in root.glob("*.png"):
    icon=root/"source/assets/MF.png"
    if icon.is_file() and p.read_bytes()==icon.read_bytes():
        dups.append(p.name);p.unlink()
# Git must never normalize the original release bytes (including CRLF).
txt(".gitattributes","* -text\n")
txt(".gitignore","__pycache__/\n*.py[cod]\n.pytest_cache/\n.venv/\n*.building.exe\n")
py_paths=sorted([*Path("source").rglob("*.py"),*Path("fluent/worker").rglob("*.py")])
py_errors={}
for p in py_paths:
    try:ast.parse(p.read_bytes(),filename=str(p))
    except (ValueError,SyntaxError) as e:py_errors[str(p)]=str(e)
assert not py_errors,py_errors
js_paths=sorted([*Path("fluent/worker").rglob("*.js"),*Path("fluent/templates").rglob("*.js")])
for p in js_paths:subprocess.run(["node","--check",str(p)],check=True)
source_files=listfiles("source")
# Keep byte-level release manifest and separately identify source provenance.
records=[{"path":p,"sha256":sha(b),"bytes":len(b)} for p,b in sorted(runtime.items())]
src_records=[{"path":p,"sha256":sha(b),"bytes":len(b)} for p,b in sorted(source_files.items())]
inv={"release":"v1.0.0","published_date":"2026-12-01","archive":{"name":"MF-Windows-x64.zip","size":asset.stat().st_size,"sha256":expected},"archive_root":str(prefix),"executable":{"path":"MF.exe","bytes":len(exe),"sha256":sha(exe),"machine":"x64","subsystem":subsystem},"bundle":{"python_version":manifest.get("python_version"),"distributions":manifest.get("distributions"),"manifest_entries":len(listed),"verified_entries":len(listed)-len(bad),"newline_only_manifest_mismatches":newline_manifest,"other_manifest_mismatches":other_manifest,"extra_files":sorted(set(runtime)-set(listed)-{"MF.exe","fluent/bundle_manifest.json"})},"release_files":records,"source_files":src_records,"source_provenance":"release ZIP" if source_in_zip else "existing source tree from upload commit 1128c20b720d772520f9fc07886a543b1598dd82; not asserted to reproduce released binary","extra_archive_files":other,"restored_changed":changed,"newline_only_restorations":normalized,"added":added,"removed_from_old_runtime":removed,"duplicate_root_artwork_removed":dups,"static_checks":{"zip_crc":"pass","archive_sha256":"pass","bundle_manifest":"pass" if not bad else "mismatch_recorded","windows_gui_pe":"pass","project_python_ast":len(py_paths),"project_javascript_syntax":len(js_paths)},"scope":"No executable or project code executed. No Windows or ANSYS validation. Release/source build equivalence not certified."}
txt("docs/release_inventory.json",json.dumps(inv,ensure_ascii=False,indent=2)+"\n")
txt("SHA256SUMS.txt","".join(r["sha256"]+"  "+r["path"]+"\n" for r in records+src_records)+ "".join(r["sha256"]+"  "+p+"\n" for p,r in sorted(other.items())))
txt("docs/RELEASE.md",f"""# MF v1.0.0 · Release verification

Published: 2026-12-01

- [Original Windows package](https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip)
- ZIP SHA-256: `{expected}`
- Original MF.exe SHA-256: `{sha(exe)}`
- Original bundled manifest: {len(listed)-len(bad)}/{len(listed)} exact matches; {len(newline_manifest)} newline-only mismatches; {len(other_manifest)} other mismatches. Original manifest retained unchanged; see inventory for details.
- Restored repository files: {len(changed)} changed ({len(normalized)} newline-only), {len(added)} added, {len(removed)} removed from the previous runtime tree.
- Project Python syntax: {len(py_paths)} files; JavaScript syntax: {len(js_paths)} files.
- Source provenance: {inv["source_provenance"]}.

The Windows executable and its adjacent fluent directory are an inseparable runtime distribution. Git stores their original release bytes without line-ending conversion. The source tree is separately recorded; no claim of byte-identical rebuild or actual ANSYS/Windows acceptance is made.

[Detailed inventory](release_inventory.json) · [File hashes](../SHA256SUMS.txt)
""")
txt("START_HERE.txt","MF v1.0.0\nDownload the full MF-Windows-x64.zip from GitHub Releases. Extract all files and run MF.exe with fluent/ alongside it. Do not download only the EXE.\nSee docs/GETTING_STARTED.md and docs/RELEASE.md.\n")
# Verify all bytes before publishing.
for r in records+src_records:assert sha((root/r["path"]).read_bytes())==r["sha256"],r["path"]
print(json.dumps({"release":inv["release"],"runtime_files":len(records),"source_files":len(src_records),"manifest":len(listed),"changed":len(changed),"newline_only":len(normalized),"removed":len(removed),"added":len(added),"source_in_zip":source_in_zip,"py":len(py_paths),"js":len(js_paths),"dups":dups,"extra":list(other),"exe_sha":sha(exe)},ensure_ascii=False))
