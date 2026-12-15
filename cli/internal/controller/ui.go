// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/controller/internal/uiapi"
	"github.com/openfjord/of-lang/cli/internal/controller/internal/webapp"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// uiAPI serves the contract in api/ui.openapi.yaml for one package. Its
// methods are the endpoints, as the generated interface names them.
type uiAPI struct {
	pkg  model.Package
	deps model.Dependencies
}

// makeUIHandler returns everything that of-lang ui serves: the API under
// /api/, and the web app at every other path.
func makeUIHandler(pkg model.Package, deps model.Dependencies) (http.Handler, error) {
	app, built, err := webapp.ReadApp()
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	strict := uiapi.NewStrictHandlerWithOptions(uiAPI{pkg: pkg, deps: deps}, nil, uiapi.StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) { writeAPIError(w, pkg, err) },
	})
	uiapi.HandlerWithOptions(strict, uiapi.StdHTTPServerOptions{
		BaseURL:          "/api",
		BaseRouter:       mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) { writeJSONError(w, http.StatusBadRequest, err) },
	})
	mux.Handle("/api/", http.NotFoundHandler())
	if built {
		mux.Handle("/", makeAppHandler(app))
	} else {
		mux.HandleFunc("/", writeNoAppPage)
	}
	return mux, nil
}

// makeAppHandler serves the files of the app. Any other path gets the app's
// index.html, so the app's own router answers it.
func makeAppHandler(app fs.FS) http.Handler {
	files := http.FileServerFS(app)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if name == "" {
			name = "index.html"
		}
		if _, err := fs.Stat(app, name); err != nil {
			http.ServeFileFS(w, r, app, "index.html")
			return
		}
		files.ServeHTTP(w, r)
	})
}

// writeNoAppPage answers in a binary built without the app.
func writeNoAppPage(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>of-lang ui</title>
<p>This of-lang was built without its web app. Clone openfjord/of-lang-ui next
to of-lang, and build of-lang with <code>scripts/embed_ui.sh</code>.</p>
<p>The API is served under <code>/api/</code>.</p>`)
}

// writeAPIError answers an endpoint that failed, with the status that the
// contract gives the error.
func writeAPIError(w http.ResponseWriter, pkg model.Package, err error) {
	var bad model.BadEditError
	switch {
	case errors.As(err, &bad):
		writeJSONError(w, http.StatusBadRequest, err)
	case errors.Is(err, model.ErrNotFound):
		writeJSONError(w, http.StatusNotFound, err)
	case errors.Is(err, model.ErrReadOnly):
		writeJSONError(w, http.StatusForbidden, err)
	case errors.Is(err, model.ErrVersionConflict), errors.Is(err, model.ErrNotInJournal):
		version, _ := model.ReadFilesVersion(pkg)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(map[string]string{"message": err.Error(), "version": version})
	default:
		writeJSONError(w, http.StatusInternalServerError, err)
	}
}

// writeJSONError answers with the contract's Error.
func writeJSONError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
}

// GetPackage answers GET /package.
func (a uiAPI) GetPackage(ctx context.Context, _ uiapi.GetPackageRequestObject) (uiapi.GetPackageResponseObject, error) {
	c, err := model.DescribePackageContents(a.deps, ctx, model.DescribePackageContentsArgs{Package: a.pkg})
	if err != nil {
		return nil, err
	}
	return uiapi.GetPackage200JSONResponse(makeAPIPackage(c)), nil
}

// makeAPIPackage turns what the model describes into the contract's Package.
// Every list is present, empty when there is nothing in it.
func makeAPIPackage(c model.DescribePackageContentsResult) uiapi.Package {
	p := uiapi.Package{
		Name:           c.Package,
		PackageVersion: c.Version,
		Version:        c.FilesVersion,
		Files:          append([]string{}, c.DefsFiles...),
		Tags:           []uiapi.Tag{},
		Dependencies:   []uiapi.Dependency{},
		Views:          []uiapi.ViewFileEntry{},
		BuiltinStylesheets: []uiapi.Renderer{
			uiapi.Flat, uiapi.Hex, uiapi.N25d,
		},
	}
	for _, t := range c.Tags {
		p.Tags = append(p.Tags, uiapi.Tag{Name: t.Name, Description: t.Description})
	}
	for _, d := range c.DependsOn {
		p.Dependencies = append(p.Dependencies, uiapi.Dependency{Name: d.Package, Version: d.Range})
	}
	for _, v := range c.Views {
		entry := uiapi.ViewFileEntry{Name: v.Name, Title: v.Title}
		if v.Description != "" {
			entry.Description = &v.Description
		}
		if v.Is != "" {
			is := uiapi.ViewFileSort(v.Is)
			entry.Is = &is
		}
		p.Views = append(p.Views, entry)
	}
	return p
}
