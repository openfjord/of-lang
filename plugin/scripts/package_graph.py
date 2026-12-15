# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml>=6"]
# ///
"""Measure how the packages of an of-lang model connect.

Usage: uv run package_graph.py <model-folder> [--architecture <package>]... [--json]

<model-folder> is the folder of a package: a meta package with its embedded
packages in packages/, or a single package. The script reads the files of
defs/ in each package and reports three measures:

- links between packages: each Link whose ends are kinds of two different
  packages, counted for each pair of packages, with the package that
  defines it;
- imports across packages: the names that each package imports from each
  other package (pkg: imports);
- imports within packages: the names that the files of a package import
  from each other (file: imports), and each pair of files that import from
  each other both ways.

It also gives the depth of the tree: the longest chain of packages, each
importing from the next. It lists each pair of packages that depend on
each other both ways,
and, for the packages named with --architecture, each product package that
depends on one of them: imports a name from it, or defines a link with an
end in it. Architecture packages depend on product packages, never the
other way around. It only counts; it does not judge the shape.
"""

from __future__ import annotations

import json
import sys
from collections import Counter, defaultdict
from pathlib import Path

import yaml

SUFFIXES = (".of.yaml", ".of.yml", ".of.json")


def find_packages(root: Path) -> dict[Path, str]:
    """Each folder that holds a package manifest, with the package's name."""
    found: dict[Path, str] = {}
    for manifest in sorted(root.rglob("package.y*ml")):
        if manifest.name not in ("package.yaml", "package.yml"):
            continue
        if ".of-lang" in manifest.parts:
            continue
        data = yaml.safe_load(manifest.read_text()) or {}
        name = data.get("package")
        if name:
            found[manifest.parent] = name
    return found


def owner(path: Path, packages: dict[Path, str]) -> Path:
    """The innermost package folder that holds path."""
    best = None
    for folder in packages:
        if folder == path or folder in path.parents:
            if best is None or len(folder.parts) > len(best.parts):
                best = folder
    assert best is not None
    return best


def used_names(items) -> list[tuple[str, str]]:
    """(local name, original name) for each item of a use list."""
    out = []
    for item in items or []:
        if isinstance(item, str):
            out.append((item, item))
        elif isinstance(item, dict) and "name" in item:
            out.append((item.get("as", item["name"]), item["name"]))
    return out


def measure(root: Path, architecture: set[str]) -> dict:
    packages = find_packages(root)
    if not packages:
        raise SystemExit(f"no package.yaml under {root}")

    across: Counter = Counter()  # (from package, to package) -> names imported
    within_names: Counter = Counter()  # package -> names imported between its files
    within_files: dict[str, set] = defaultdict(set)  # package -> {(file, file)}
    links: Counter = Counter()  # (from-end package, to-end package, defined in) -> count

    for folder, pkg in packages.items():
        defs = folder / "defs"
        if not defs.is_dir():
            continue
        for path in sorted(defs.rglob("*")):
            if not path.name.endswith(SUFFIXES) or owner(path, packages) != folder:
                continue
            doc = yaml.safe_load(path.read_text()) or {}
            here = str(path.relative_to(folder))
            # Where each name used in this file comes from.
            origin: dict[str, str] = {}
            for imp in doc.get("import", []) or []:
                source = str(imp.get("from", ""))
                names = used_names(imp.get("use"))
                if source.startswith("pkg:"):
                    other = source[len("pkg:"):]
                    across[(pkg, other)] += len(names)
                    for local, _ in names:
                        origin[local] = other
                elif source.startswith("file:"):
                    target = (path.parent / source[len("file:"):]).resolve()
                    try:
                        there = str(target.relative_to(folder.resolve()))
                    except ValueError:
                        there = str(target)
                    within_names[pkg] += len(names)
                    within_files[pkg].add((here, there))
            for key, stmt in doc.items():
                if key == "import" or not isinstance(stmt, dict):
                    continue
                if stmt.get("is") != "Link":
                    continue
                ends = (origin.get(stmt.get("from"), pkg), origin.get(stmt.get("to"), pkg))
                if len({ends[0], ends[1], pkg}) > 1:
                    links[(ends[0], ends[1], pkg)] += 1

    both_ways_files = {
        pkg: sorted({tuple(sorted(p)) for p in pairs if (p[1], p[0]) in pairs and p[0] != p[1]})
        for pkg, pairs in within_files.items()
    }
    depends = {(a, b) for (a, b), n in across.items()}
    both_ways_packages = sorted({tuple(sorted(p)) for p in depends if (p[1], p[0]) in depends})

    unknown = architecture - set(packages.values())
    if unknown:
        raise SystemExit(f"not a package of the model: {', '.join(sorted(unknown))}")
    wrong_way = sorted(
        {(a, b, "imports") for (a, b) in across if a not in architecture and b in architecture}
        | {
            (d, end, "links")
            for (f, t, d) in links
            for end in (f, t)
            if d not in architecture and end in architecture
        }
    )

    chain = longest_chain(depends)

    return {
        "packages": sorted(packages.values()),
        "depth": max(len(chain) - 1, 0),
        "longestChain": chain,
        "architecture": sorted(architecture),
        "productDependsOnArchitecture": [
            {"product": a, "architecture": b, "by": how} for a, b, how in wrong_way
        ],
        "linksBetweenPackages": [
            {"from": a, "to": b, "definedIn": d, "links": n}
            for (a, b, d), n in sorted(links.items(), key=lambda x: -x[1])
        ],
        "importsAcrossPackages": [
            {"from": a, "to": b, "names": n}
            for (a, b), n in sorted(across.items(), key=lambda x: -x[1])
        ],
        "importsWithinPackages": [
            {
                "package": pkg,
                "names": within_names[pkg],
                "fileImports": len(within_files[pkg]),
                "filesBothWays": [list(p) for p in both_ways_files.get(pkg, [])],
            }
            for pkg in sorted(set(within_names) | set(within_files))
        ],
        "packagesBothWays": [list(p) for p in both_ways_packages],
        "totals": {
            "linksBetweenPackages": sum(links.values()),
            "namesImportedAcrossPackages": sum(across.values()),
            "namesImportedWithinPackages": sum(within_names.values()),
        },
    }


def longest_chain(depends: set[tuple[str, str]]) -> list[str]:
    """The longest chain of packages, each importing from the next."""
    uses: dict[str, set[str]] = defaultdict(set)
    for a, b in depends:
        if a != b:
            uses[a].add(b)
    best: dict[str, list[str]] = {}

    def walk(p: str, seen: frozenset[str]) -> list[str]:
        if p in best:
            return best[p]
        longest = [p]
        for q in sorted(uses[p]):
            if q in seen:  # a cycle: stop there
                continue
            tail = walk(q, seen | {q})
            if len(tail) + 1 > len(longest):
                longest = [p] + tail
        best[p] = longest
        return longest

    chains = [walk(p, frozenset({p})) for p in sorted(uses)]
    return max(chains, key=len, default=[])


def print_text(r: dict) -> None:
    t = r["totals"]
    print(f"Packages: {len(r['packages'])}")
    print(f"Depth of the tree: {r['depth']}" + (f"  ({' -> '.join(r['longestChain'])})" if r["depth"] else ""))
    print(f"Links between packages: {t['linksBetweenPackages']}")
    for e in r["linksBetweenPackages"]:
        print(f"  {e['links']:4}  {e['from']} -> {e['to']}  (defined in {e['definedIn']})")
    print(f"Names imported across packages: {t['namesImportedAcrossPackages']}")
    for e in r["importsAcrossPackages"]:
        print(f"  {e['names']:4}  {e['from']} uses {e['to']}")
    print(f"Names imported within packages: {t['namesImportedWithinPackages']}")
    for e in r["importsWithinPackages"]:
        print(f"  {e['names']:4}  {e['package']}  ({e['fileImports']} file imports)")
        for a, b in e["filesBothWays"]:
            print(f"          both ways: {a} <-> {b}")
    if r["architecture"]:
        wrong = r["productDependsOnArchitecture"]
        print(f"Product packages that depend on architecture packages: {len(wrong)}")
        for e in wrong:
            print(f"  {e['product']} -> {e['architecture']}  (by {e['by']})")
    if r["packagesBothWays"]:
        print("Packages that depend on each other both ways:")
        for a, b in r["packagesBothWays"]:
            print(f"  {a} <-> {b}")


def main() -> None:
    args = sys.argv[1:]
    as_json = "--json" in args
    args = [a for a in args if a != "--json"]
    architecture: set[str] = set()
    rest: list[str] = []
    i = 0
    while i < len(args):
        if args[i] == "--architecture" and i + 1 < len(args):
            architecture.add(args[i + 1])
            i += 2
        elif args[i].startswith("--architecture="):
            architecture.add(args[i].split("=", 1)[1])
            i += 1
        else:
            rest.append(args[i])
            i += 1
    if len(rest) != 1:
        raise SystemExit(__doc__.split("\n\n")[1])
    result = measure(Path(rest[0]), architecture)
    if as_json:
        print(json.dumps(result, indent=2))
    else:
        print_text(result)


if __name__ == "__main__":
    main()
