# /// script
# requires-python = ">=3.10"
# dependencies = ["pyyaml>=6"]
# ///
"""Measure how the packages of an of-lang model connect.

Usage: uv run package_graph.py <model-folder> [--architecture <package>]...
       [--keys <package>]... [--json]

<model-folder> is the folder of a package: a meta package with its embedded
packages in packages/, or a single package. The script reads the files of
defs/ in each package and reports three measures:

- links between packages: each Link whose ends are kinds of two different
  packages, counted for each pair of packages, with the package that
  defines it;
- imports across packages: the names that each package imports from each
  other package (pkg: imports);
- imports within packages: the names that the files of a package import
  from each other (file: imports).

It also gives the depth of the tree: the longest chain of packages, each
importing from the next. A package named with --keys holds the shared keys
and sits under the tree: it does not count in the depth, and it must
depend on no package; the script lists each package it depends on. It lists every circle: each group of packages,
or of files of one package, that depend on each other, directly or through
others. A circle is never allowed. And, for the packages named with
--architecture, each product package that depends on one of them: imports a name from it, or defines a link with an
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
# The names of a package's manifest. package.yaml and package.yml are the
# names that versions of of-lang before 0.6 used; they are read too, so the
# script also measures a model that is not renamed yet.
MANIFESTS = ("package.of.yaml", "package.of.yml", "package.yaml", "package.yml")


def find_packages(root: Path) -> dict[Path, str]:
    """Each folder that holds a package manifest, with the package's name."""
    found: dict[Path, str] = {}
    for manifest in sorted(root.rglob("package.*")):
        if manifest.name not in MANIFESTS:
            continue
        if ".of-lang" in manifest.parts or manifest.parent in found:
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


def measure(root: Path, architecture: set[str], keys: set[str] = frozenset()) -> dict:
    packages = find_packages(root)
    if not packages:
        raise SystemExit(f"no package.of.yaml under {root}")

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

    file_circles = {pkg: circles(pairs) for pkg, pairs in within_files.items()}
    depends = {(a, b) for (a, b), n in across.items()}
    package_circles = circles(depends)

    unknown = (architecture | keys) - set(packages.values())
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

    chain = longest_chain({(a, b) for (a, b) in depends if a not in keys and b not in keys})
    keys_depend = sorted((a, b) for (a, b) in depends if a in keys and a != b)

    return {
        "packages": sorted(packages.values()),
        "depth": max(len(chain) - 1, 0),
        "longestChain": chain,
        "keys": sorted(keys),
        "keysDependOn": [{"keys": a, "dependsOn": b} for a, b in keys_depend],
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
                "fileCircles": file_circles.get(pkg, []),
            }
            for pkg in sorted(set(within_names) | set(within_files))
        ],
        "packageCircles": package_circles,
        "totals": {
            "linksBetweenPackages": sum(links.values()),
            "namesImportedAcrossPackages": sum(across.values()),
            "namesImportedWithinPackages": sum(within_names.values()),
        },
    }


def circles(edges) -> list[list[str]]:
    """Each group of nodes that reach each other (a strongly connected
    component of more than one node, or a node that reaches itself), sorted."""
    graph: dict[str, set[str]] = defaultdict(set)
    for a, b in edges:
        graph[a].add(b)
        graph.setdefault(b, set())
    index: dict[str, int] = {}
    low: dict[str, int] = {}
    stack: list[str] = []
    on_stack: set[str] = set()
    found: list[list[str]] = []
    counter = [0]

    def visit(v: str) -> None:
        index[v] = low[v] = counter[0]
        counter[0] += 1
        stack.append(v)
        on_stack.add(v)
        for w in sorted(graph[v]):
            if w not in index:
                visit(w)
                low[v] = min(low[v], low[w])
            elif w in on_stack:
                low[v] = min(low[v], index[w])
        if low[v] == index[v]:
            group = []
            while True:
                w = stack.pop()
                on_stack.discard(w)
                group.append(w)
                if w == v:
                    break
            if len(group) > 1 or v in graph[v]:
                found.append(sorted(group))

    sys.setrecursionlimit(max(1000, 4 * len(graph)))
    for v in sorted(graph):
        if v not in index:
            visit(v)
    return sorted(found)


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
        for c in e["fileCircles"]:
            print(f"          circle of {len(c)} files: {', '.join(c)}")
    if r["keys"]:
        print(f"Keys packages that depend on a package: {len(r['keysDependOn'])}")
        for e in r["keysDependOn"]:
            print(f"  {e['keys']} -> {e['dependsOn']}")
    if r["architecture"]:
        wrong = r["productDependsOnArchitecture"]
        print(f"Product packages that depend on architecture packages: {len(wrong)}")
        for e in wrong:
            print(f"  {e['product']} -> {e['architecture']}  (by {e['by']})")
    circles_of_files = sum(len(e["fileCircles"]) for e in r["importsWithinPackages"])
    print(f"Circles: {len(r['packageCircles'])} of packages, {circles_of_files} of files")
    for c in r["packageCircles"]:
        print(f"  circle of {len(c)} packages: {', '.join(c)}")


def main() -> None:
    args = sys.argv[1:]
    as_json = "--json" in args
    args = [a for a in args if a != "--json"]
    named: dict[str, set[str]] = {"--architecture": set(), "--keys": set()}
    rest: list[str] = []
    i = 0
    while i < len(args):
        option, _, value = args[i].partition("=")
        if option in named and value:
            named[option].add(value)
            i += 1
        elif args[i] in named and i + 1 < len(args):
            named[args[i]].add(args[i + 1])
            i += 2
        else:
            rest.append(args[i])
            i += 1
    if len(rest) != 1:
        raise SystemExit(__doc__.split("\n\n")[1])
    result = measure(Path(rest[0]), named["--architecture"], named["--keys"])
    if as_json:
        print(json.dumps(result, indent=2))
    else:
        print_text(result)


if __name__ == "__main__":
    main()
