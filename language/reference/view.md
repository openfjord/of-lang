---
title: Views and stylesheets — The OpenFjord modeling language
---

# Views and stylesheets

> Part of [the reference](../README.md#reference).

A view presents a package. It chooses what to show, how to group and order
it, and where things go in relation to each other. A stylesheet says how a
view looks: the shape and the projection of the map, its colors, and exact
positions.

A view has no authority. It defines nothing, and no fact, rule or count
depends on it. Two views can present the same package in two ways, and the
package means the same thing.

Views and stylesheets are files in the folder `views/` at the top of the
package ([PK1](package.md#layout)):

```
platform/
  package.yaml
  defs/
  views/
    privacy.yaml          # a view
    printed.yaml          # a stylesheet
```

`of-lang ui` draws a view with a stylesheet. The page
[Stylesheets](https://github.com/openfjord/of-lang-ui/blob/main/docs/stylesheets.md)
of `of-lang ui` tells how each key draws.

## A view

```yaml
# views/privacy.yaml
is: View
title: Privacy
description: What a privacy review reads.
stylesheet: printed
show:
  - { tag: privacy }
hide:
  - { file: defs/names.of.yaml }
order:
  - defs/table.of.yaml
groups:
  - title: Data
    select:
      - { kind: Table }
      - { kind: DataClass }
anchors:
  PublicService: { below: Service }
  DataClass:     { below: Table }
```

| Key | Required | Value |
|---|---|---|
| `is` | yes | `View` |
| `title` | no | the name that the view is shown by; without it, the name of the file |
| `description` | no | what the view is for |
| `stylesheet` | no | the stylesheet that draws the view: a stylesheet of `views/`, or one that comes with the tool; without it, `flat` |
| `show` | no | selectors: the view shows only what they choose; without `show`, it shows every definition |
| `hide` | no | selectors: the view hides what they choose, even when `show` chooses it |
| `order` | no | files of `defs/`, in the order that the view shows them |
| `groups` | no | groups, each a `title` and a `select` of selectors, which gather definitions apart from their files |
| `anchors` | no | where boxes go, each next to another box |

A selector is an object of conditions, such as `{ kind: Table }` or
`{ tag: privacy, file: defs/service.of.yaml }`. Each condition must hold.
The conditions are `kind`, `link`, `valueType`, `action`, `actor`,
`extends`, `tag`, `file`, `package`, `future` and `pending`.

An anchor of a view places a box next to another box, on one of four sides:
`rightOf`, `leftOf`, `above` or `below`. It says where a box goes in relation
to another, so it holds whatever the map looks like. It names no position
and no distance: those belong to a stylesheet.

The view named `default`, in `views/default.yaml`, is the view that tools
open first. A package with no such file has a default view that shows every
definition.

## A stylesheet

```yaml
# views/printed.yaml
is: Stylesheet
title: Printed
extends: flat
style:
  - select: { kind: DataClass }
    color: crimson
    emphasis: strong
css: |
  .of-box[data-sort="valueType"] { font-style: italic; }
anchors:
  Service:   { x: 0, y: 0 }
  DataClass: { below: Table, gap: 60 }
```

| Key | Required | Value |
|---|---|---|
| `is` | yes | `Stylesheet` |
| `title` | no | the name that the stylesheet is shown by; without it, the name of the file |
| `description` | no | what the stylesheet is for |
| `extends` | no | the stylesheet that comes with the tool that this one starts from; without it, `flat` |
| `style` | no | rules, each a `select` with one selector and properties: `color`, `emphasis`, `collapsed` |
| `css` | no | CSS that the map adds to its page as it is |
| `anchors` | no | where boxes, packages and bands go: a position, or next to a box with a gap |

Three stylesheets come with the tool. A view or a stylesheet names them
without a file:

| Stylesheet | Draws a view as |
|---|---|
| `flat` | a map of boxes, in bands, with arrows between them |
| `hex` | a map of hexagons: each definition is a cell, next to what it links to |
| `2.5d` | the map of hexagons in perspective, with cells raised by their links |

A stylesheet works with any view. Its anchors override the anchors of the
view: when both place one box, the stylesheet's anchor wins. A stylesheet
can make an anchor specific, with a position such as `{ x: 0, y: 0 }` or a
gap. Positions and gaps are in the units of the drawing that the stylesheet
extends, so a stylesheet that extends `flat` places boxes in the units of
the map of boxes.

## Checks

`of-lang check` reads `views/`. A view has no authority, so each problem in
`views/` is a warning, never an error: a package with a broken view is still
valid, and the warning says what to fix. A tool that draws a view leaves out
what it cannot use.

## Rules

- **VW1.** Each file in `views/` MUST be named with lowercase letters,
  digits and hyphens, starting with a letter, and end in `.yaml`. Its name
  without `.yaml` is the name of the view or the stylesheet. It MUST hold a
  mapping whose `is` is `View` or `Stylesheet`.
- **VW2.** A view MUST hold only the keys of a view, and a stylesheet only
  the keys of a stylesheet, each with a value of the form that its table
  gives. A selector MUST have one condition or more, each one that
  selectors list. Two groups MUST NOT have the same title, and a file MUST
  NOT be in `order` twice.
- **VW3.** Each name in a view or a stylesheet MUST be there to name: a
  definition of the sort that the condition names, which the package defines
  or imports; a tag of the package; a file of `defs/`; the package or one of
  its dependencies; for `stylesheet`, a stylesheet of `views/` or one that
  comes with the tool; for `extends`, one that comes with the tool. A
  selector SHOULD choose something.
- **VW4.** An anchor of a view MUST place a box next to one other box, with
  one of `rightOf`, `leftOf`, `above` and `below`, and nothing else. An
  anchor of a stylesheet MUST be a position, with `x` and `y`, or next to one
  other box, with an optional `gap`. Only a stylesheet places a package or a
  band, and only by a position. Anchors MUST NOT go round in a circle, such
  as `Table` right of `Service` and `Service` left of `Table`.
- **VW5.** The tool MUST report each problem in `views/` as a warning.
