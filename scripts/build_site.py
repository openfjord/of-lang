# SPDX-License-Identifier: Apache-2.0
# /// script
# requires-python = ">=3.12"
# dependencies = ["markdown-it-py==3.0.0", "pygments==2.18.0", "pyyaml==6.0.2"]
# ///
"""Build the documentation site from the Markdown files of this repository.

A Markdown file is a page of the site when it starts with a block that gives
its ``title``. ``docs/home.md`` is the home page, a ``README.md`` becomes the
``index.html`` of its folder, and any other file keeps its name, with ``.html``. Links between pages are rewritten,
and a link to any other file of the repository goes to GitHub. The site
leaves out the text between a line ``<!-- not on the site -->`` and a line
``<!-- end -->``, which GitHub shows. The build fails
when a link points at a file or a heading that does not exist, or when a page
is missing from the navigation.

When the environment variable ``CLOUDFLARE_ANALYTICS_TOKEN`` holds the token
of a site in Cloudflare Web Analytics, each page loads its beacon, which
counts visits without cookies. Without the variable, the pages load no
analytics.

Usage: uv run scripts/build_site.py [output folder, default _site]
"""

import hashlib
import html
import json
import os
import posixpath
import re
import shutil
import sys
from collections.abc import Mapping, Sequence
from dataclasses import dataclass
from pathlib import Path
from typing import cast

import yaml
from markdown_it import MarkdownIt
from markdown_it.token import Token
from pygments import highlight
from pygments.formatters import HtmlFormatter
from pygments.lexers import get_lexer_by_name
from pygments.util import ClassNotFound

REPO = Path(__file__).resolve().parents[1]
ASSETS = Path(__file__).resolve().parent / "site"
GITHUB = "https://github.com/openfjord/of-lang"
SITE_NAME = "The OpenFjord modeling language"
HOME = "docs/home.md"
SKIPPED_FOLDERS = frozenset({"_site", "node_modules"})
# The tool's copy of the docs, which of-lang docs embeds: the site has the
# pages themselves, so it leaves the copy out.
SKIPPED_PATHS = ("cli/internal/controller/internal/langdocs/pages/",)
IMAGE_ENDINGS = frozenset({".png", ".svg", ".jpg", ".jpeg", ".gif", ".webp"})
HAS_SCHEME = re.compile(r"^[a-zA-Z][a-zA-Z0-9+.-]*:|^//")
HTML_LINK = re.compile(r'\b(src|href)="([^"]*)"')
FRONT_MATTER = re.compile(r"\A---\n(.*?)\n---\n", re.DOTALL)
NOT_ON_SITE = re.compile(
    r"^<!-- not on the site -->\n.*?^<!-- end -->\n\n?", re.DOTALL | re.MULTILINE
)
DARK_STYLE = "github-dark"
LIGHT_STYLE = "default"
LOGO = "docs/images/openfjord.png"
SITE_URL = "https://lang.openfjord.io/"
SHARE_IMAGE = "docs/images/share.png"
SUMMARY_LENGTH = 200
SVG_IMAGE = re.compile(r'<img src="([^"]+\.svg)"[^>]*>')
THEMED = 'class="d-root"'
LIGHT_COLORS = re.compile(
    r"@media \(prefers-color-scheme:\s*light\)\s*\{\s*\.d-root\s*\{([^}]*)\}\s*\}"
)
ANALYTICS_TOKEN = re.compile(r"^[0-9a-f]{32}$")
ANALYTICS_BEACON = "https://static.cloudflareinsights.com/beacon.min.js"
VOCABULARY = ("language/README.md", "Vocabulary")

# The icon of each word of the vocabulary: its name in the Tabler Icons font
# and its code point. scripts/site/tabler-icons.woff2 holds only these icons.
ICONS: Mapping[str, tuple[str, str]] = {
    "package": ("package", "eaff"),
    "statement": ("braces", "ebcc"),
    "definition": ("vocabulary", "ef1e"),
    "kind": ("category", "f1f6"),
    "field": ("forms", "ee8f"),
    "value type": ("ruler-2", "eed2"),
    "link": ("link", "eade"),
    "doc": ("file-text", "eaa2"),
    "tag": ("tag", "10096"),
    "rule": ("shield-check", "eb22"),
    "fact": ("circle-dot", "efb1"),
    "derived fact": ("circle-dotted", "ed28"),
    "test": ("flask", "ebd2"),
    "derived term": ("hierarchy-2", "ee9d"),
    "actor": ("fingerprint", "ebd1"),
    "action": ("bolt", "ea38"),
}

# The pages that are about one word of the vocabulary. The icon of the word
# is next to the title of the page and next to its entry in the navigation.
PAGE_WORDS: Mapping[str, str] = {
    "language/reference/files.md": "statement",
    "language/reference/package.md": "package",
    "language/reference/kind.md": "kind",
    "language/reference/link.md": "link",
    "language/reference/tag.md": "tag",
    "language/reference/constraint.md": "rule",
    "language/reference/derivative.md": "rule",
    "language/reference/fact.md": "fact",
    "language/reference/test.md": "test",
    "language/reference/action.md": "action",
    "language/reference/actor.md": "actor",
}


@dataclass(frozen=True)
class Section:
    """One group of the navigation.

    The group holds the listed pages, and then each page in ``folder`` that
    the ``index`` page links to, in the order of the links. With ``grouped``,
    the linked pages go in smaller groups, one for each heading of the index
    page that has links under it.
    """

    title: str
    pages: tuple[str, ...] = ()
    index: str = ""
    folder: str = ""
    grouped: bool = False


SECTIONS = (
    Section("", pages=(HOME, "language/README.md")),
    Section(
        "Tutorial",
        pages=("docs/introduction/README.md",),
        index="docs/introduction/README.md",
        folder="docs/introduction/",
    ),
    Section(
        "By example",
        pages=("docs/by-example/README.md",),
        index="docs/by-example/README.md",
        folder="docs/by-example/",
        grouped=True,
    ),
    Section(
        "About",
        pages=(
            "language/cheatsheet.md",
            "docs/why.md",
            "docs/design.md",
            "cli/README.md",
        ),
    ),
    Section("Reference", index="language/README.md", folder="language/reference/"),
)


@dataclass(frozen=True)
class Page:
    """One Markdown file of the site, parsed."""

    path: str
    title: str
    heading: str
    tokens: tuple[Token, ...]
    anchors: frozenset[str]
    links: tuple[str, ...]
    link_headings: tuple[str, ...]


@dataclass(frozen=True)
class Target:
    """Where a link goes: the address to write, or the problem with it."""

    url: str = ""
    asset: str = ""
    problem: str = ""


def output_path(path: str) -> str:
    """Return where a page lands in the site."""
    if path == HOME:
        return "index.html"
    folder, name = posixpath.split(path)
    stem = "index" if name == "README.md" else name.removesuffix(".md")
    return posixpath.join(folder, stem + ".html")


def relative_url(from_page: str, to_file: str) -> str:
    """Return the address of a site file as seen from a page."""
    return posixpath.relpath(to_file, posixpath.dirname(output_path(from_page)) or ".")


def slug(text: str, seen: int) -> str:
    """Return the id that GitHub gives a heading: its text, and a number when the text repeats."""
    base = re.sub(r"[^\w\- ]", "", text.strip().lower()).replace(" ", "-")
    return base if seen == 0 else f"{base}-{seen}"


def plain_text(inline: Token) -> str:
    """Return the text of an inline token without its markup."""
    return "".join(
        child.content
        for child in inline.children or ()
        if child.type in {"text", "code_inline"}
    )


def highlighted(code: str, language: str, _attrs: str) -> str:
    """Return a code block as HTML with a class on each kind of word."""
    try:
        lexer = get_lexer_by_name(language) if language else None
    except ClassNotFound:
        lexer = None
    if lexer is None:
        return html.escape(code)
    return cast("str", highlight(code, lexer, HtmlFormatter(nowrap=True)))


def markdown() -> MarkdownIt:
    """Return a reader that follows the rules GitHub uses for Markdown files."""
    reader = MarkdownIt("commonmark", {"html": True, "highlight": highlighted})
    return reader.enable(["table", "strikethrough"])


def parse(path: str, text: str) -> Page | None:
    """Parse a Markdown file. None when it does not give a title."""
    front = FRONT_MATTER.match(text)
    meta = cast("object", yaml.safe_load(front.group(1))) if front else None
    title = (
        cast("Mapping[str, object]", meta).get("title")
        if isinstance(meta, dict)
        else None
    )
    if front is None or not isinstance(title, str):
        return None
    shown = NOT_ON_SITE.sub("", text[front.end() :])
    body = re.sub(r"(?m)^<table>$", '<table class="steps">', shown)
    tokens = markdown().parse(body)
    counts: dict[str, int] = {}
    heading = ""
    links: list[str] = []
    link_headings: list[str] = []
    section = ""
    for index, token in enumerate(tokens):
        if token.type == "heading_open":
            text_of = plain_text(tokens[index + 1])
            section = text_of if token.tag == "h2" else section
            base = slug(text_of, 0)
            token.attrSet("id", slug(text_of, counts.get(base, 0)))
            counts[base] = counts.get(base, 0) + 1
            heading = heading or text_of
        found = [
            str(child.attrGet("href"))
            for child in token.children or ()
            if child.type == "link_open"
        ]
        links.extend(found)
        link_headings.extend(section for _ in found)
    anchors = frozenset(
        str(t.attrGet("id")) for t in tokens if t.type == "heading_open"
    )
    return Page(
        path, title, heading, tuple(tokens), anchors, tuple(links), tuple(link_headings)
    )


def repo_path(page: str, link: str) -> str:
    """Return the file of the repository that a relative link names."""
    start = "" if link.startswith("/") else posixpath.dirname(page)
    joined = posixpath.normpath(posixpath.join(start, link.lstrip("/")))
    return "" if joined == "." else joined


def resolve(
    page: Page, link: str, pages: Mapping[str, Page], files: frozenset[str]
) -> Target:
    """Decide where a link of a page goes."""
    if HAS_SCHEME.match(link):
        return Target(url=link)
    path_part, _, fragment = link.partition("#")
    if not path_part:
        ok = not fragment or fragment in page.anchors
        return Target(url=link) if ok else Target(problem=f"no heading #{fragment}")
    return resolve_file(page, repo_path(page.path, path_part), fragment, pages, files)


def resolve_file(
    page: Page,
    path: str,
    fragment: str,
    pages: Mapping[str, Page],
    files: frozenset[str],
) -> Target:
    """Decide where a link to a file or a folder of the repository goes."""
    is_folder = any(f.startswith(path + "/") for f in files) or not path
    page_path = posixpath.join(path, "README.md") if is_folder else path
    if page_path in pages:
        if fragment and fragment not in pages[page_path].anchors:
            return Target(problem=f"{page_path} has no heading #{fragment}")
        url = relative_url(page.path, output_path(page_path))
        return Target(url=url + (f"#{fragment}" if fragment else ""))
    if is_folder:
        return Target(url=f"{GITHUB}/tree/main/{path}")
    if path not in files:
        return Target(problem=f"no file {path}")
    if posixpath.splitext(path)[1].lower() in IMAGE_ENDINGS:
        return Target(url=relative_url(page.path, path), asset=path)
    return Target(url=f"{GITHUB}/blob/main/{path}")


def rewritten(
    page: Page, pages: Mapping[str, Page], files: frozenset[str]
) -> tuple[frozenset[str], tuple[str, ...]]:
    """Point every link of a page at its place. Return the assets used and the problems."""
    assets: set[str] = set()
    problems: list[str] = []

    def address(link: str) -> str:
        target = resolve(page, link, pages, files)
        if target.problem:
            problems.append(f"{page.path}: link {link}: {target.problem}")
            return link
        if target.asset:
            assets.add(target.asset)
        return target.url

    def in_html(found: re.Match[str]) -> str:
        return (
            f'{found.group(1)}="{html.escape(address(html.unescape(found.group(2))))}"'
        )

    for token in page.tokens:
        for part in (token, *(token.children or ())):
            if part.type == "link_open":
                part.attrSet("href", address(str(part.attrGet("href"))))
            elif part.type == "image":
                part.attrSet("src", address(str(part.attrGet("src"))))
            elif part.type in {"html_block", "html_inline"}:
                part.content = HTML_LINK.sub(in_html, part.content)
    return frozenset(assets), tuple(problems)


@dataclass(frozen=True)
class Group:
    """One group of the navigation: its pages, and then its smaller groups."""

    title: str
    pages: tuple[str, ...]
    parts: tuple[tuple[str, tuple[str, ...]], ...] = ()


def linked_files(index: Page | None) -> tuple[tuple[str, str], ...]:
    """Return each file that a page links to, in order, with the heading above the link."""
    if index is None:
        return ()
    return tuple(
        (heading, repo_path(index.path, link.partition("#")[0]))
        for heading, link in zip(index.link_headings, index.links, strict=True)
        if not HAS_SCHEME.match(link) and link.partition("#")[0]
    )


def navigation(pages: Mapping[str, Page]) -> tuple[Group, ...]:
    """Return each group of the navigation with the pages it holds, in order."""
    groups: list[Group] = []
    for section in SECTIONS:
        listed = tuple(p for p in section.pages if p in pages)
        linked: dict[str, str] = {}
        for heading, path in linked_files(pages.get(section.index)):
            if path.startswith(section.folder) and path in pages and path not in listed:
                linked.setdefault(path, heading)
        if not section.grouped:
            groups.append(Group(section.title, (*listed, *linked)))
            continue
        headings = tuple(dict.fromkeys(linked.values()))
        parts = tuple(
            (heading, tuple(p for p, h in linked.items() if h == heading))
            for heading in headings
        )
        groups.append(Group(section.title, listed, parts))
    return tuple(groups)


def group_pages(group: Group) -> tuple[str, ...]:
    """Return every page of a group, also the pages of its smaller groups."""
    return (*group.pages, *(path for _, paths in group.parts for path in paths))


def label(page: Page, group: str) -> str:
    """Return the words that the navigation shows for a page."""
    if page.path == HOME:
        return "Home"
    if page.path.endswith("README.md") and group not in {"", "About"}:
        return "Overview"
    return page.heading or page.title


def icon_html(word: str) -> str:
    """Return the icon of a word of the vocabulary. An empty word gives an empty place."""
    name = f" ti-{ICONS[word][0]}" if word else ""
    return f'<i class="ti{name}" aria-hidden="true"></i>'


def icon_rules() -> str:
    """Return the style rules that give each icon its sign in the font."""
    return "\n".join(
        f'.ti-{name}::before {{ content: "\\{code}"; }}'
        for name, code in sorted(ICONS.values())
    )


def icon_problems(pages: Mapping[str, Page]) -> tuple[str, ...]:
    """Name each thing that stops every word from having an icon of its own."""
    path, heading = VOCABULARY
    words = vocabulary_words(pages[path], heading) if path in pages else ()
    names = [name for name, _ in ICONS.values()]
    return (
        *(f"{path}: the word {w} has no icon" for w in words if w not in ICONS),
        *(
            f"the icon of {w} is for a word that is not in the vocabulary"
            for w in ICONS
            if w not in words
        ),
        *(
            f"the icon {n} is the icon of two words"
            for n in sorted(set(names))
            if names.count(n) > 1
        ),
        *(
            f"{p}: the page is about {w}, which has no icon"
            for p, w in PAGE_WORDS.items()
            if w not in ICONS
        ),
        *(
            f"{p}: the page with an icon does not exist"
            for p in PAGE_WORDS
            if p not in pages
        ),
    )


def vocabulary_cells(page: Page, heading: str) -> tuple[Token, ...]:
    """Return the first cell of each row of the table under a heading of a page."""
    cells: list[Token] = []
    under = False
    for index, token in enumerate(page.tokens):
        if token.type == "heading_open":
            under = plain_text(page.tokens[index + 1]) == heading
        elif (
            under
            and token.type == "tr_open"
            and page.tokens[index + 1].type == "td_open"
        ):
            cells.append(page.tokens[index + 2])
    return tuple(cells)


def vocabulary_words(page: Page, heading: str) -> tuple[str, ...]:
    """Return the words that the vocabulary table of a page lists."""
    return tuple(plain_text(cell) for cell in vocabulary_cells(page, heading))


def add_icons(page: Page) -> None:
    """Put the icons in a page: at its title, and at each word of the vocabulary table."""
    marked: list[tuple[Token, str]] = []
    if page.path in PAGE_WORDS:
        title = next(
            page.tokens[index + 1]
            for index, token in enumerate(page.tokens)
            if token.type == "heading_open" and token.tag == "h1"
        )
        marked.append((title, PAGE_WORDS[page.path]))
    if page.path == VOCABULARY[0]:
        marked.extend(
            (cell, plain_text(cell)) for cell in vocabulary_cells(page, VOCABULARY[1])
        )
    for inline, word in marked:
        if word in ICONS:
            icon = Token("html_inline", "", 0, content=icon_html(word) + " ")
            inline.children = [icon, *(inline.children or [])]


def inline_diagrams(page: Page, files: frozenset[str]) -> None:
    """Draw each diagram into the page, so that it follows the theme of the site.

    A diagram is an SVG file that marks its top element with the class
    ``d-root`` and gives its light colors in one block for readers whose system
    is set to light. As an image, the file follows the system. In the page, the
    same block applies when the site is set to light.
    """

    def drawn(found: re.Match[str]) -> str:
        path = repo_path(page.path, html.unescape(found.group(1)))
        if path not in files:
            return found.group(0)
        svg = (REPO / path).read_text()
        if THEMED not in svg:
            return found.group(0)
        return LIGHT_COLORS.sub(
            lambda light: f':root[data-theme="light"] .d-root{{{light.group(1)}}}', svg
        )

    for token in page.tokens:
        if token.type == "html_block":
            token.content = SVG_IMAGE.sub(drawn, token.content)


def links_html(
    paths: Sequence[str], group: str, pages: Mapping[str, Page], current: Page
) -> str:
    """Return a list of links to pages, as seen from one page.

    When a page of the list has an icon, each page of the list has a place
    for one, so that the names are in line.
    """
    with_icons = any(path in PAGE_WORDS for path in paths)
    items: list[str] = []
    for path in paths:
        here = ' aria-current="page"' if path == current.path else ""
        url = html.escape(relative_url(current.path, output_path(path)))
        name = html.escape(label(pages[path], group))
        icon = icon_html(PAGE_WORDS.get(path, "")) if with_icons else ""
        items.append(f'<li><a href="{url}"{here}>{icon}{name}</a></li>')
    return "<ul>\n" + "\n".join(items) + "\n</ul>"


def navigation_html(
    groups: Sequence[Group], pages: Mapping[str, Page], current: Page
) -> str:
    """Return the navigation as seen from one page.

    A smaller group is closed, unless it holds the page.
    """
    parts: list[str] = []
    for group in groups:
        if group.title:
            parts.append(f'<p class="group">{html.escape(group.title)}</p>')
        parts.append(links_html(group.pages, group.title, pages, current))
        for title, paths in group.parts:
            is_open = " open" if current.path in paths else ""
            parts.append(f"<details{is_open}><summary>{html.escape(title)}</summary>")
            parts.append(links_html(paths, group.title, pages, current))
            parts.append("</details>")
    return "\n".join(parts)


@dataclass(frozen=True)
class Place:
    """Where a page is in the navigation: its group, and its smaller group if it has one."""

    path: str
    group: str
    part: str = ""

    def section(self) -> str:
        """Return the name of the smallest group that holds the page."""
        return self.part or self.group


def reading_order(groups: Sequence[Group]) -> tuple[Place, ...]:
    """Return every page in the order of the navigation, with where it is."""
    return tuple(
        place
        for group in groups
        for place in (
            *(Place(path, group.title) for path in group.pages),
            *(
                Place(path, group.title, part)
                for part, paths in group.parts
                for path in paths
            ),
        )
    )


def starts_section(before: Place, after: Place) -> bool:
    """Tell whether the page after another is in a new section.

    A smaller group is a section too, but the first page of a smaller group
    does not start a section when the page before is the overview of its group.
    """
    if before.group != after.group:
        return True
    return bool(before.part) and before.part != after.part


def pager_html(order: Sequence[Place], pages: Mapping[str, Page], current: Page) -> str:
    """Return the links to the page before and the page after a page.

    When the page after starts a new section, its link names the section.
    When the page before is in another section, its link names that section.
    """
    index = next(i for i, place in enumerate(order) if place.path == current.path)
    here = order[index]

    def link(place: Place, kind: str, label_text: str, title: str, note: str) -> str:
        url = html.escape(relative_url(current.path, output_path(place.path)))
        extra = f'<span class="section">{html.escape(note)}</span>' if note else ""
        return (
            f'<a class="{kind}" href="{url}"><span class="label">{label_text}</span>'
            f'<span class="title">{html.escape(title)}</span>{extra}</a>'
        )

    links: list[str] = []
    if index > 0:
        before = order[index - 1]
        name = label(pages[before.path], before.group)
        note = ""
        if starts_section(before, here):
            note = " › ".join(t for t in (before.group, before.part) if t)
            if before.group == here.group:
                note = before.part
        links.append(link(before, "prev", "← Previous", name, note))
    if index + 1 < len(order):
        after = order[index + 1]
        name = label(pages[after.path], after.group)
        if starts_section(here, after):
            links.append(
                link(
                    after,
                    "next new",
                    "Next section →",
                    after.section(),
                    f"Starts with: {name}",
                )
            )
        else:
            links.append(link(after, "next", "Next →", name, ""))
    return (
        '<div class="pager" role="navigation" aria-label="Previous and next page">\n'
        + "\n".join(links)
        + "\n</div>"
    )


def code_colors() -> str:
    """Return the style rules that color code, for the dark and the light theme."""

    def rules(style: str, prefix: str) -> str:
        defs = cast("str", HtmlFormatter(style=style).get_style_defs(prefix))
        return "\n".join(
            line for line in defs.splitlines() if re.match(r"^\S.* \.\w+ \{", line)
        )

    light = ':root[data-theme="light"] pre'
    reset = (
        f"{light} span {{ color: inherit; font-weight: inherit; font-style: inherit; }}"
    )
    return "\n".join((rules(DARK_STYLE, "pre"), reset, rules(LIGHT_STYLE, light)))


def analytics_html(token: str) -> str:
    """Return the script that loads the Cloudflare Web Analytics beacon.

    The token is empty when the site has no analytics, and then the pages
    load no script.
    """
    if not token:
        return ""
    beacon = html.escape(json.dumps({"token": token}))
    return f'<script defer src="{ANALYTICS_BEACON}" data-cf-beacon="{beacon}"></script>'


def summary(page: Page) -> str:
    """Return the first paragraph of a page as plain text, for the preview of a link."""
    for index, token in enumerate(page.tokens):
        if token.type == "paragraph_open" and token.level == 0:
            words = "".join(
                " " if child.type == "softbreak" else child.content
                for child in page.tokens[index + 1].children or ()
                if child.type in {"text", "code_inline", "softbreak"}
            )
            text = " ".join(words.split())
            if len(text) <= SUMMARY_LENGTH:
                return text
            return text[:SUMMARY_LENGTH].rsplit(" ", 1)[0].rstrip(",;:") + "…"
    return SITE_NAME


def page_url(page: Page) -> str:
    """Return the address of a page on the site."""
    return SITE_URL + output_path(page.path).removesuffix("index.html")


def page_html(
    page: Page, nav: str, pager: str, template: str, version: str, analytics: str
) -> str:
    """Return the whole HTML file of a page."""
    body = markdown().renderer.render(list(page.tokens), markdown().options, {})
    values = {
        "title": html.escape(page.title),
        "site": html.escape(SITE_NAME),
        "home": html.escape(relative_url(page.path, output_path(HOME))),
        "assets": html.escape(relative_url(page.path, "assets")),
        "logo": html.escape(relative_url(page.path, LOGO)),
        "version": version,
        "repo": html.escape(GITHUB),
        "description": html.escape(summary(page)),
        "url": html.escape(page_url(page)),
        "share": html.escape(SITE_URL + SHARE_IMAGE),
        "nav": nav,
        "body": body,
        "pager": pager,
        "analytics": analytics,
    }
    return re.sub(r"\{\{(\w+)\}\}", lambda found: values[found.group(1)], template)


def assets_version(generated: Mapping[str, str]) -> str:
    """Return a short name for the content of the style, script and font files.

    Each page asks for these files with this name in the address. Thus, a
    browser that kept an earlier copy of a file gets the file again when its
    content is different.
    """
    digest = hashlib.sha256()
    for path in sorted(ASSETS.iterdir()):
        digest.update(path.read_bytes())
    for name in sorted(generated):
        digest.update(generated[name].encode())
    return digest.hexdigest()[:10]


def repo_files() -> frozenset[str]:
    """Return every file of the repository, as a path from its top."""
    return frozenset(
        path.relative_to(REPO).as_posix()
        for path in REPO.rglob("*")
        if path.is_file()
        and not path.relative_to(REPO).as_posix().startswith(SKIPPED_PATHS)
        and not any(
            part.startswith(".") or part in SKIPPED_FOLDERS
            for part in path.relative_to(REPO).parts
        )
    )


def main(arguments: Sequence[str]) -> int:
    """Build the site and print each problem."""
    out = Path(arguments[0]).resolve() if arguments else REPO / "_site"
    files = repo_files()
    parsed = (
        parse(path, (REPO / path).read_text())
        for path in sorted(files)
        if path.endswith(".md")
    )
    pages = {page.path: page for page in parsed if page is not None}
    groups = navigation(pages)
    order = reading_order(groups)
    in_navigation = {path for group in groups for path in group_pages(group)}
    problems = [
        *(
            f"{path}: the page is not in the navigation"
            for path in sorted(pages.keys() - in_navigation)
        ),
        *icon_problems(pages),
    ]
    token = os.environ.get("CLOUDFLARE_ANALYTICS_TOKEN", "").strip()
    if token and not ANALYTICS_TOKEN.match(token):
        problems.append(
            "CLOUDFLARE_ANALYTICS_TOKEN: the token must be 32 lowercase hexadecimal digits"
        )
    analytics = analytics_html(token if ANALYTICS_TOKEN.match(token) else "")
    template = (ASSETS / "page.html").read_text()
    generated = {"code.css": code_colors(), "icons.css": icon_rules()}
    version = assets_version(generated)

    shutil.rmtree(out, ignore_errors=True)
    (out / "assets").mkdir(parents=True)
    for name in ("style.css", "theme.js", "tabler-icons.woff2", "tabler-icons.LICENSE"):
        shutil.copy(ASSETS / name, out / "assets" / name)
    for name, text in generated.items():
        (out / "assets" / name).write_text(text)
    for image in (LOGO, SHARE_IMAGE):
        (out / image).parent.mkdir(parents=True, exist_ok=True)
        shutil.copy(REPO / image, out / image)
    (out / ".nojekyll").write_text("")
    for page in pages.values():
        inline_diagrams(page, files)
        assets, found = rewritten(page, pages, files)
        problems.extend(found)
        add_icons(page)
        target = out / output_path(page.path)
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(
            page_html(
                page,
                navigation_html(groups, pages, page),
                pager_html(order, pages, page),
                template,
                version,
                analytics,
            )
        )
        for asset in assets:
            (out / asset).parent.mkdir(parents=True, exist_ok=True)
            shutil.copy(REPO / asset, out / asset)

    for problem in problems:
        print(problem, file=sys.stderr)
    print(f"{len(pages)} pages built in {out}, {len(problems)} problems")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
