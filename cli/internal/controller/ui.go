// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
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

// errNotBuilt is the error of an endpoint of the contract that of-lang ui
// does not serve yet.
var errNotBuilt = errors.New("not built yet")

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
		ResponseErrorHandlerFunc: writeAPIError,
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
<p>This of-lang was built without its web app. Run <code>pnpm install</code> and
<code>pnpm build</code> in <code>ui/</code>, then build of-lang again.</p>
<p>The API is served under <code>/api/</code>.</p>`)
}

// writeAPIError answers an endpoint that failed.
func writeAPIError(w http.ResponseWriter, _ *http.Request, err error) {
	if errors.Is(err, errNotBuilt) {
		writeJSONError(w, http.StatusNotImplemented, err)
		return
	}
	writeJSONError(w, http.StatusInternalServerError, err)
}

// writeJSONError answers with the contract's Error.
func writeJSONError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, "{\"message\":%q}\n", err.Error())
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
		Stylesheets:    []uiapi.StylesheetEntry{},
	}
	for _, t := range c.Tags {
		p.Tags = append(p.Tags, uiapi.Tag{Name: t.Name, Description: t.Description})
	}
	for _, d := range c.DependsOn {
		p.Dependencies = append(p.Dependencies, uiapi.Dependency{Name: d.Package, Version: d.Range})
	}
	for _, s := range c.Stylesheets {
		var desc *string
		if s.Description != "" {
			desc = &s.Description
		}
		p.Stylesheets = append(p.Stylesheets, uiapi.StylesheetEntry{Description: desc, Name: s.Name, Title: s.Title})
	}
	return p
}

// The endpoints that are not built yet.

// GetProblems answers GET /problems.
func (uiAPI) GetProblems(context.Context, uiapi.GetProblemsRequestObject) (uiapi.GetProblemsResponseObject, error) {
	return nil, errNotBuilt
}

// GetMap answers GET /maps/{stylesheet}.
func (uiAPI) GetMap(context.Context, uiapi.GetMapRequestObject) (uiapi.GetMapResponseObject, error) {
	return nil, errNotBuilt
}

// CreateDefinition answers POST /definitions.
func (uiAPI) CreateDefinition(context.Context, uiapi.CreateDefinitionRequestObject) (uiapi.CreateDefinitionResponseObject, error) {
	return nil, errNotBuilt
}

// GetDefinition answers GET /definitions/{name}.
func (uiAPI) GetDefinition(context.Context, uiapi.GetDefinitionRequestObject) (uiapi.GetDefinitionResponseObject, error) {
	return nil, errNotBuilt
}

// ReplaceDefinitionText answers PUT /definitions/{name}.
func (uiAPI) ReplaceDefinitionText(context.Context, uiapi.ReplaceDefinitionTextRequestObject) (uiapi.ReplaceDefinitionTextResponseObject, error) {
	return nil, errNotBuilt
}

// DeleteDefinition answers DELETE /definitions/{name}.
func (uiAPI) DeleteDefinition(context.Context, uiapi.DeleteDefinitionRequestObject) (uiapi.DeleteDefinitionResponseObject, error) {
	return nil, errNotBuilt
}

// ApplyEdits answers POST /edits.
func (uiAPI) ApplyEdits(context.Context, uiapi.ApplyEditsRequestObject) (uiapi.ApplyEditsResponseObject, error) {
	return nil, errNotBuilt
}

// StreamEvents answers GET /events.
func (uiAPI) StreamEvents(context.Context, uiapi.StreamEventsRequestObject) (uiapi.StreamEventsResponseObject, error) {
	return nil, errNotBuilt
}

// GetStylesheet answers GET /stylesheets/{stylesheet}.
func (uiAPI) GetStylesheet(context.Context, uiapi.GetStylesheetRequestObject) (uiapi.GetStylesheetResponseObject, error) {
	return nil, errNotBuilt
}

// PutStylesheet answers PUT /stylesheets/{stylesheet}.
func (uiAPI) PutStylesheet(context.Context, uiapi.PutStylesheetRequestObject) (uiapi.PutStylesheetResponseObject, error) {
	return nil, errNotBuilt
}

// DeleteStylesheet answers DELETE /stylesheets/{stylesheet}.
func (uiAPI) DeleteStylesheet(context.Context, uiapi.DeleteStylesheetRequestObject) (uiapi.DeleteStylesheetResponseObject, error) {
	return nil, errNotBuilt
}
