# The built web app

The web app of `of-lang ui` goes into `app/` here, and `of-lang` embeds it.
The app is in the repository openfjord/of-lang-ui. `scripts/embed_ui.sh`
builds it from a checkout beside this repository, and a release downloads
the release of it that `ui-version.txt`, beside this folder, names. Git
ignores `app/`. A binary built without it serves a page that says how to
build the app.
