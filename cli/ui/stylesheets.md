# Stylesheets of `of-lang ui`

**Draft.** `of-lang ui` does not exist yet.

`of-lang ui` draws the definitions of a package as a map. A stylesheet
changes that map: what it shows, how it groups and orders it, and how it
looks.

A stylesheet is a plain YAML file in a small format of its own. It is not
part of the language: it holds no statements, `of-lang check` does not read
it, and it changes nothing that the package means.

## The package in the examples

Every example on this page is a stylesheet of the package `@acme/platform`,
in the folder `examples/platform` of this repository. Its definitions are
in these files:

| File | Kinds | Value types | Links |
|---|---|---|---|
| `defs/service.of.yaml` | `Service`, `PublicService` and `SharedService`, which extend `Service` | | `ownedBy`, `dependsOn`, `readsTable`, `writesTable` |
| `defs/table.of.yaml` | `Table`, `DataClass` | | `holdsData` |
| `defs/privacy.of.yaml` | | | `handlesData`, `declaresData` |
| `defs/backups.of.yaml` | `Region`, `Backup` | `Sensitivity`, `Day` | `backupOf`, `storedIn` |
| `defs/names.of.yaml` | | `Name`, `Seconds`, `URL`, `Percent` | |
| `defs/team.of.yaml` | | | `dependsOnTeam` |
| `defs/regions.of.yaml` | | | `runByTeam`, `servesSalesRegion` |

The package has two tags, `privacy` and `backups`. It uses the kind `Team`
from its dependency `@acme/org`.

## The default map

With no stylesheet, `of-lang ui` draws the default map:

- The package is a large box. Each file of `defs/` is a band in it, with the
  name of the file on top. `@acme/org` is a smaller box beside it, which
  holds only `Team`.
- Each kind, value type, action and actor is a box in the band of its file.
  The box of a kind has a row for each field and for each link that the kind
  gives a count. In the band of `defs/service.of.yaml`, `Service` is above
  `PublicService` and `SharedService`, since they extend it.
- Each link is an arrow from its `from` kind to its `to` kind: `holdsData`
  goes from `Table` to `DataClass`. A link that the package only derives is
  dashed. The map draws only the arrows of the box that you select.
- Rules and docs are not boxes. When you select `Backup`, the panel beside
  the map lists the rules that name it, such as `backupInAllowedRegion`.
- The tags `privacy` and `backups` are switches above the map. Switch off
  `backups`, and the boxes that only `backups` tags leave the map.

## A first stylesheet

```yaml
# styles/privacy.yaml
title: Privacy
show:
  - { tag: privacy }
style:
  - select: { kind: DataClass }
    color: crimson
```

The map of this stylesheet shows only what carries the tag `privacy`, so
`Region`, `Backup` and the rest of the backups leave it. The box of
`DataClass` is crimson.

## Where stylesheets are

Each stylesheet is a file in the folder `styles/` of the package. The name of
the file, without `.yaml`, is the name of the stylesheet: `styles/privacy.yaml`
is the stylesheet `privacy`. A name is lowercase letters, digits and hyphens,
and starts with a letter.

`of-lang ui` opens `styles/default.yaml` first, when the package has it.
Without it, it opens the default map.

## Selectors

A selector chooses definitions. Each key of `show`, `hide`, `groups` and
`style` takes selectors. A selector is an object of conditions, written
between braces:

```yaml
{ kind: DataClass }              # the kind DataClass
{ link: holdsData }              # the link holdsData
{ valueType: Seconds }           # the value type Seconds
{ extends: Service }             # PublicService and SharedService, but not Service
{ tag: backups }                 # each definition that carries the tag backups
{ file: defs/table.of.yaml }     # Table, DataClass and holdsData
{ package: "@acme/org" }         # Team, the one definition that the package uses from @acme/org
{ future: true }                 # each future statement
{ pending: true }                # each definition that a pending change adds, removes or updates
```

`action` and `actor` choose an action or an actor by its name, as `kind`
chooses a kind.

A selector with two conditions chooses what meets both:

```yaml
{ tag: privacy, file: defs/service.of.yaml }   # what carries privacy in service.of.yaml:
                                               # Service, PublicService, dependsOn, readsTable, writesTable
```

A list of selectors chooses what meets one of them:

```yaml
- { kind: Service }
- { extends: Service }     # together: Service, PublicService and SharedService
```

A name in a selector is a definition of the package, or one that it
imports, such as `Team`.

## The keys of a stylesheet

### `title` and `description`

```yaml
title: Privacy
description: What a privacy review reads.
```

The map shows the title in its list of stylesheets, and the description
under it. Without a title, the map shows the name of the file.

### `show`

```yaml
show:
  - { tag: privacy }
```

The map shows only what the list chooses. Without `show`, it shows every
definition.

### `hide`

```yaml
show:
  - { tag: privacy }
hide:
  - { file: defs/names.of.yaml }
```

The map hides what the list chooses. This map shows what carries `privacy`,
except the value types of `defs/names.of.yaml`: `Name`, `Seconds`, `URL`
and `Percent` carry `privacy`, but they are hidden. When `show` and `hide` both
choose a definition, it is hidden.

An arrow shows only when the boxes at both of its ends show. Hide `Table`,
and `holdsData`, `readsTable` and `writesTable` leave the map with it.

### `order`

```yaml
order:
  - defs/table.of.yaml
  - defs/service.of.yaml
```

The band of `defs/table.of.yaml` comes first, then the band of
`defs/service.of.yaml`. The other bands follow, in the default order.

### `groups`

```yaml
groups:
  - title: Services
    select:
      - { kind: Service }
      - { extends: Service }
  - title: Data
    select:
      - { kind: Table }
      - { kind: DataClass }
```

Each group is a band that the stylesheet adds. `Service`, `PublicService`
and `SharedService` move from the band of `defs/service.of.yaml` into a band
named Services. `Table` and `DataClass` move into a band named Data. The
groups come before the bands of the files, in the order of the list. A
definition that two groups choose is in the first one.

### `style`

```yaml
style:
  - select: { tag: privacy }
    color: light-dark(#2f6fb0, #7fb0e6)
  - select: { kind: DataClass }
    color: crimson
    emphasis: strong
  - select: { future: true }
    emphasis: faint
```

Each item gives its properties to what its `select` chooses. Every box and
arrow that carries `privacy` is blue, dark on a light page and light on a
dark page, except `DataClass`, which is crimson,
with a thick border. Future statements are pale.

The items apply in the order of the list, and a later item wins: `DataClass`
carries `privacy`, so the first item makes it blue, and the second makes it
crimson. Its `select` takes one selector, not a list.

| Property | Values | What it changes |
|---|---|---|
| `color` | a CSS color | the color of the box or the arrow |
| `emphasis` | `strong`, `normal`, `faint` | `strong` gives a thick border or line, `faint` makes it pale |
| `collapsed` | `true`, `false` | with `true`, the box shows only its name, with no rows |

`color` takes any color of CSS (Cascading Style Sheets):

```yaml
color: crimson                        # one of the color names of CSS
color: "#2f6fb0"                      # hex, in quotes, since YAML reads # as a comment
color: oklch(55% 0.15 250)            # rgb(), hsl(), oklch() and the other functions of CSS
color: light-dark(#2f6fb0, #7fb0e6)   # the first on a light page, the second on a dark page
```

A color with no `light-dark()` is the same on light and dark pages. The map
keeps the text of a box readable on its color: dark text on a light color,
light text on a dark one.

### `css`

`css` is CSS for what the properties cannot say.
The map adds it to its page as it is.

```yaml
css: |
  .of-box[data-sort="valueType"] { font-style: italic; }
  .of-band[data-group="Data"] { background: #fff7ed; }
```

The names of value types are in italics, and the band Data is a light
orange. The map marks its parts so that CSS can choose them:

| Part | Class | Attributes |
|---|---|---|
| a box | `of-box` | `data-name`; `data-sort`, which is `kind`, `valueType`, `action` or `actor`; `data-file`; `data-package`; `data-tags`, the tags separated by spaces |
| an arrow | `of-arrow` | `data-name`, `data-from`, `data-to` |
| a band | `of-band` | `data-file` for the band of a file, `data-group` with the title for a group |

`of-lang ui` does not check `css`.

## Anchors

`anchor` is kept for a later version. It will pin some boxes, at a position
of their own or next to a different box, and pack the other boxes around
them. Until then, a stylesheet cannot have it.

## What `of-lang ui` checks

`of-lang ui` checks a stylesheet each time it reads it, and shows what it
finds beside the map. A stylesheet with errors still draws: the map leaves
out what it cannot use.

Errors:

- a key that this page does not describe, `anchor` included
- `title`, `description` or `css` that is not a string
- a selector that is not an object with one condition or more, or a
  condition that [selectors](#selectors) does not list
- a name that is not a definition of that sort which the package can use,
  such as `{ kind: holdsData }`, since `holdsData` is a link
- a tag that the package does not have, a file that is not in `defs/`, or a
  package that is neither the package nor a dependency
- an item of `order` that is not a file of `defs/`, or that is there twice
- a group with no `title` or no `select`, or two groups with the same title
- an item of `style` with no `select` or no property, a `color` that is
  not a color of CSS, or an `emphasis` or `collapsed` with a value that the
  table of properties does not list

Warnings:

- a selector that chooses nothing, such as `{ extends: Table }`, since no
  kind extends `Table`
