// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/openfjord/of-lang/cli/internal/controller/internal/uiapi"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// convertJSON turns a value of the model into a type of the contract, or
// back, through their JSON, which is the same: the contract's unions decode
// themselves this way.
func convertJSON[T any](v any) (T, error) {
	var out T
	data, err := json.Marshal(v)
	if err != nil {
		return out, fmt.Errorf("write %T: %w", v, err)
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return out, fmt.Errorf("read %T: %w", out, err)
	}
	return out, nil
}

// makeEditResult turns the answer to an edit into the contract's.
func makeEditResult(r model.EditResult) (uiapi.EditedJSONResponse, error) {
	problems := r.Problems
	if problems == nil {
		problems = []model.UIProblem{}
	}
	return convertJSON[uiapi.EditedJSONResponse](map[string]any{"version": r.Version, "problems": problems})
}

// GetProblems answers GET /problems.
func (a uiAPI) GetProblems(ctx context.Context, _ uiapi.GetProblemsRequestObject) (uiapi.GetProblemsResponseObject, error) {
	checked, err := model.CheckPackage(a.deps, ctx, model.CheckPackageArgs{Package: a.pkg})
	if err != nil {
		return nil, err
	}
	version, err := model.ReadFilesVersion(a.pkg)
	if err != nil {
		return nil, err
	}
	r, err := makeEditResult(model.EditResult{Version: version, Problems: makeUIProblems(a.pkg, checked.Diagnostics)})
	if err != nil {
		return nil, err
	}
	return uiapi.GetProblems200JSONResponse(r), nil
}

// makeUIProblems turns diagnostics into the problems of the contract, with
// paths from the package's folder.
func makeUIProblems(pkg model.Package, ds []model.Diagnostic) []model.UIProblem {
	out := []model.UIProblem{}
	for _, d := range ds {
		sev := "error"
		if d.Warning {
			sev = "warning"
		}
		file := d.Pos.File
		if len(file) > len(pkg.Origin) && file[:len(pkg.Origin)+1] == pkg.Origin+"/" {
			file = file[len(pkg.Origin)+1:]
		}
		out = append(out, model.UIProblem{Severity: sev, Rule: d.Rule, Message: d.Message, File: file, Line: d.Pos.Line})
	}
	return out
}

// GetMap answers GET /maps/{view}.
func (a uiAPI) GetMap(ctx context.Context, r uiapi.GetMapRequestObject) (uiapi.GetMapResponseObject, error) {
	args := model.DrawMapArgs{Package: a.pkg, View: r.View}
	if r.Params.Stylesheet != nil {
		args.Stylesheet = *r.Params.Stylesheet
	}
	drawn, err := model.DrawMap(a.deps, ctx, args)
	if err != nil {
		return nil, err
	}
	m, err := convertJSON[uiapi.Map](drawn.Map)
	if err != nil {
		return nil, err
	}
	return uiapi.GetMap200JSONResponse(m), nil
}

// GetDefinition answers GET /definitions/{name}.
func (a uiAPI) GetDefinition(ctx context.Context, r uiapi.GetDefinitionRequestObject) (uiapi.GetDefinitionResponseObject, error) {
	d, err := model.ReadDefinition(a.deps, ctx, model.ReadDefinitionArgs{Package: a.pkg, Name: r.Name})
	if err != nil {
		return nil, err
	}
	refs := func(rs []model.Reference) []map[string]string {
		out := []map[string]string{}
		for _, x := range rs {
			m := map[string]string{"name": x.Name, "package": x.Package}
			if x.Says != "" {
				m["says"] = x.Says
			}
			out = append(out, m)
		}
		return out
	}
	body := map[string]any{
		"name": d.Name, "sort": d.Sort, "package": d.Package, "file": d.File, "line": d.Line,
		"text": d.Text, "readOnly": d.ReadOnly, "version": d.Version, "tags": d.Tags,
		"namedBy": map[string]any{
			"rules": refs(d.NamedBy.Rules), "docs": refs(d.NamedBy.Docs),
			"kinds": refs(d.NamedBy.Kinds), "links": refs(d.NamedBy.Links),
		},
		"problems": slices.Concat([]model.UIProblem{}, d.Problems),
	}
	if d.Definition != "" {
		body["definition"] = d.Definition
	}
	out, err := convertJSON[uiapi.DefinitionDetail](body)
	if err != nil {
		return nil, err
	}
	return uiapi.GetDefinition200JSONResponse(out), nil
}

// ReplaceDefinitionText answers PUT /definitions/{name}.
func (a uiAPI) ReplaceDefinitionText(ctx context.Context, r uiapi.ReplaceDefinitionTextRequestObject) (uiapi.ReplaceDefinitionTextResponseObject, error) {
	res, err := model.ReplaceDefinitionText(a.deps, ctx, model.ReplaceDefinitionTextArgs{
		Package: a.pkg, Name: r.Name, BaseVersion: r.Body.BaseVersion, Text: r.Body.Text,
	})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.ReplaceDefinitionText200JSONResponse{EditedJSONResponse: out}, nil
}

// CreateDefinition answers POST /definitions.
func (a uiAPI) CreateDefinition(ctx context.Context, r uiapi.CreateDefinitionRequestObject) (uiapi.CreateDefinitionResponseObject, error) {
	after := ""
	if r.Body.After != nil {
		after = *r.Body.After
	}
	res, err := model.CreateDefinition(a.deps, ctx, model.CreateDefinitionArgs{
		Package: a.pkg, BaseVersion: r.Body.BaseVersion, File: r.Body.File, Text: r.Body.Text, After: after,
	})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.CreateDefinition200JSONResponse{EditedJSONResponse: out}, nil
}

// DeleteDefinition answers DELETE /definitions/{name}.
func (a uiAPI) DeleteDefinition(ctx context.Context, r uiapi.DeleteDefinitionRequestObject) (uiapi.DeleteDefinitionResponseObject, error) {
	res, err := model.DeleteDefinition(a.deps, ctx, model.DeleteDefinitionArgs{
		Package: a.pkg, Name: r.Name, BaseVersion: r.Params.BaseVersion,
	})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.DeleteDefinition200JSONResponse{EditedJSONResponse: out}, nil
}

// ApplyEdits answers POST /edits.
func (a uiAPI) ApplyEdits(ctx context.Context, r uiapi.ApplyEditsRequestObject) (uiapi.ApplyEditsResponseObject, error) {
	ops, err := convertJSON[[]model.Operation](r.Body.Operations)
	if err != nil {
		return nil, model.BadEditError{Reason: err.Error()}
	}
	res, err := model.ApplyEdits(a.deps, ctx, model.ApplyEditsArgs{Package: a.pkg, BaseVersion: r.Body.BaseVersion, Operations: ops})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.ApplyEdits200JSONResponse{EditedJSONResponse: out}, nil
}

// GetJournal answers GET /journal.
func (a uiAPI) GetJournal(ctx context.Context, _ uiapi.GetJournalRequestObject) (uiapi.GetJournalResponseObject, error) {
	j, err := model.DescribeJournal(a.deps, ctx, model.DescribeJournalArgs{Package: a.pkg})
	if err != nil {
		return nil, err
	}
	return uiapi.GetJournal200JSONResponse{Undo: j.Undo, Redo: j.Redo}, nil
}

// UndoEdit answers POST /journal/undo.
func (a uiAPI) UndoEdit(ctx context.Context, _ uiapi.UndoEditRequestObject) (uiapi.UndoEditResponseObject, error) {
	res, err := model.UndoEdit(a.deps, ctx, model.UndoEditArgs{Package: a.pkg})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.UndoEdit200JSONResponse{EditedJSONResponse: out}, nil
}

// RedoEdit answers POST /journal/redo.
func (a uiAPI) RedoEdit(ctx context.Context, _ uiapi.RedoEditRequestObject) (uiapi.RedoEditResponseObject, error) {
	res, err := model.RedoEdit(a.deps, ctx, model.RedoEditArgs{Package: a.pkg})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.RedoEdit200JSONResponse{EditedJSONResponse: out}, nil
}

// GetViewFile answers GET /views/{name}.
func (a uiAPI) GetViewFile(ctx context.Context, r uiapi.GetViewFileRequestObject) (uiapi.GetViewFileResponseObject, error) {
	vf, err := model.ReadViewFile(a.deps, ctx, model.ReadViewFileArgs{Package: a.pkg, Name: r.Name})
	if err != nil {
		return nil, err
	}
	out, err := convertJSON[uiapi.ViewFileDetail](map[string]any{
		"name": r.Name, "file": vf.Object, "text": vf.Text, "version": vf.Version,
		"problems": slices.Concat([]model.UIProblem{}, vf.Problems),
	})
	if err != nil {
		// A file that does not fit the contract's shape still opens as
		// text, with its problems.
		out, err = convertJSON[uiapi.ViewFileDetail](map[string]any{
			"name": r.Name, "file": map[string]any{}, "text": vf.Text, "version": vf.Version,
			"problems": slices.Concat([]model.UIProblem{}, vf.Problems),
		})
		if err != nil {
			return nil, err
		}
	}
	return uiapi.GetViewFile200JSONResponse(out), nil
}

// PutViewFile answers PUT /views/{name}.
func (a uiAPI) PutViewFile(ctx context.Context, r uiapi.PutViewFileRequestObject) (uiapi.PutViewFileResponseObject, error) {
	args := model.WriteViewFileArgs{Package: a.pkg, Name: r.Name, BaseVersion: r.Body.BaseVersion, Text: r.Body.Text}
	if r.Body.File != nil {
		object, err := convertJSON[map[string]any](r.Body.File)
		if err != nil {
			return nil, model.BadEditError{Reason: err.Error()}
		}
		args.Object = object
	}
	res, err := model.WriteViewFile(a.deps, ctx, args)
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.PutViewFile200JSONResponse{EditedJSONResponse: out}, nil
}

// DeleteViewFile answers DELETE /views/{name}.
func (a uiAPI) DeleteViewFile(ctx context.Context, r uiapi.DeleteViewFileRequestObject) (uiapi.DeleteViewFileResponseObject, error) {
	res, err := model.DeleteViewFile(a.deps, ctx, model.DeleteViewFileArgs{Package: a.pkg, Name: r.Name, BaseVersion: r.Params.BaseVersion})
	if err != nil {
		return nil, err
	}
	out, err := makeEditResult(res)
	if err != nil {
		return nil, err
	}
	return uiapi.DeleteViewFile200JSONResponse{EditedJSONResponse: out}, nil
}

// eventPoll is how often the event stream looks at the files.
const eventPoll = 700 * time.Millisecond

// StreamEvents answers GET /events: an event each time the files of the
// package change, whoever changed them. It looks at the files' hashes, so
// it needs nothing from the operating system.
func (a uiAPI) StreamEvents(ctx context.Context, _ uiapi.StreamEventsRequestObject) (uiapi.StreamEventsResponseObject, error) {
	version, files, err := model.ReadFileVersions(a.pkg)
	if err != nil {
		return nil, err
	}
	reader, writer := io.Pipe()
	go streamChanges(ctx, a.pkg, writer, version, files)
	return uiapi.StreamEvents200TexteventStreamResponse{Body: reader}, nil
}

// streamChanges writes an event for each change of the files, until the
// request ends or the reader goes.
func streamChanges(ctx context.Context, pkg model.Package, w *io.PipeWriter, version string, files map[string]string) {
	defer w.Close()
	if _, err := fmt.Fprintf(w, ": connected\n\n"); err != nil {
		return
	}
	tick := time.NewTicker(eventPoll)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		next, nextFiles, err := model.ReadFileVersions(pkg)
		if err != nil || next == version {
			continue
		}
		changed := []string{}
		for p, h := range nextFiles {
			if files[p] != h {
				changed = append(changed, p)
			}
		}
		for p := range files {
			if _, ok := nextFiles[p]; !ok {
				changed = append(changed, p)
			}
		}
		slices.Sort(changed)
		data, err := json.Marshal(map[string]any{"version": next, "files": changed})
		if err != nil {
			continue
		}
		if _, err := fmt.Fprintf(w, "event: changed\ndata: %s\n\n", data); err != nil {
			return
		}
		version, files = next, nextFiles
	}
}
