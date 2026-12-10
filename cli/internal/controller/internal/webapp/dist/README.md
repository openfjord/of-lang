# The built web app

`pnpm build` in `ui/` writes the web app of `of-lang ui` into `app/` here, and
`of-lang` embeds it. Git ignores `app/`: release builds run `pnpm build`
before `go build`. A binary built without it serves a page that says how to
build the app.
