"""Rebuild core.json.gz from Nigeria Core's published package. Run: python3 -I packs/ng/core.py package.tgz

Take package.tgz from github.com/digitalhealth-gov-ng/ng-core at the commit below. Only the definitions
a check needs are kept: no examples, paper registers, contact details or explanations.
"""
import gzip, hashlib, json, pathlib, sys, tarfile

COMMIT = "8a765517d1ec364bd5b9a0c483b57878cb91c0e1"  # branch published, 20 December 2026, version 0.1.0
SHA256 = "d8e7e14dcb9e99cacb73596868ae3e7b01162cb83fa81818806a768cd46b49fb"

raw = pathlib.Path(sys.argv[1]).read_bytes()
if hashlib.sha256(raw).hexdigest() != SHA256:
    sys.exit("This is not the package Harmattan was tested with. Test the new one, then change COMMIT and SHA256.")
keep = []
with tarfile.open(sys.argv[1]) as tar:
    for m in sorted(tar.getmembers(), key=lambda m: m.name):
        if m.name.count("/") != 1 or not m.name.startswith("package/") or not m.name.endswith(".json"):
            continue
        d = json.loads(tar.extractfile(m).read().decode("utf-8-sig"))
        if d.get("resourceType") not in ("StructureDefinition", "ValueSet", "CodeSystem") or d.get("kind") == "logical":
            continue
        for k in ("text", "contact", "publisher", "mapping", "differential"):
            d.pop(k, None)
        for e in d.get("snapshot", {}).get("element", []):
            for k in ("short", "definition", "comment", "requirements", "alias", "example", "mapping"):
                e.pop(k, None)
        keep.append(d)
out = json.dumps(keep, separators=(",", ":"), ensure_ascii=False).encode()
pathlib.Path(__file__).with_name("core.json.gz").write_bytes(gzip.compress(out, 9, mtime=0))
print(len(keep), "definitions")
