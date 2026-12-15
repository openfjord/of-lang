// SPDX-License-Identifier: Apache-2.0

package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/openfjord/of-lang/cli/internal/model/internal/definitions"
)

// The journal of of-lang ui's edits keeps, for each edit, each file that the
// edit wrote, as it was before the edit and after it. Undo puts the files
// back as they were before, and redo writes them as they were after. The
// journal is local state, which the dependencies keep apart from the
// package: nothing in the package refers to it.

// The most that the journal keeps. Past either, it forgets the oldest edits.
const (
	journalMaxSteps = 200
	journalMaxBytes = 16 << 20
)

// ErrNotInJournal is the error of an undo or a redo that cannot apply: there
// is nothing to undo or redo, or a file changed since the edit.
var ErrNotInJournal = errors.New("cannot undo or redo")

// journal is what undo and redo can do. In both lists, the step that applies
// next is the last one.
type journal struct {
	Undo []journalStep `json:"undo"`
	Redo []journalStep `json:"redo"`
}

// journalStep is one edit: a short label, and each file it wrote.
type journalStep struct {
	Label string        `json:"label"`
	Files []journalFile `json:"files"`
}

// journalFile is one file of an edit, before and after it. A missing text
// is a file that is not there.
type journalFile struct {
	File   string  `json:"file"`
	Before *string `json:"before,omitempty"`
	After  *string `json:"after,omitempty"`
}

// readJournal reads the journal of a package. A package with no journal, or
// whose journal cannot be read as one, has an empty journal: the journal is
// a convenience, and an edit never fails for it.
func readJournal(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package) (journal, error) {
	if deps.ReadJournal == nil {
		return journal{}, nil
	}
	data, err := deps.ReadJournal(ctx, pkg)
	if err != nil {
		return journal{}, fmt.Errorf("read the journal: %w", err)
	}
	var j journal
	if len(data) == 0 || json.Unmarshal(data, &j) != nil {
		return journal{}, nil
	}
	return j, nil
}

// saveJournal writes the journal of a package, after it forgets the oldest
// edits that do not fit.
func saveJournal(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package, j journal) error {
	if deps.WriteJournal == nil {
		return nil
	}
	if len(j.Undo) > journalMaxSteps {
		j.Undo = j.Undo[len(j.Undo)-journalMaxSteps:]
	}
	for {
		data, err := json.Marshal(j)
		if err != nil {
			return fmt.Errorf("write the journal: %w", err)
		}
		if len(data) <= journalMaxBytes || len(j.Undo)+len(j.Redo) == 0 {
			if err := deps.WriteJournal(ctx, pkg, data); err != nil {
				return fmt.Errorf("write the journal: %w", err)
			}
			return nil
		}
		if len(j.Undo) > 0 {
			j.Undo = j.Undo[1:]
		} else {
			j.Redo = j.Redo[1:]
		}
	}
}

// readText returns the text of a file of a package, or nothing when the
// file is not there.
func readText(pkg definitions.Package, file string) (*string, error) {
	data, err := fs.ReadFile(pkg.Files, file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", file, err)
	}
	text := string(data)
	return &text, nil
}

// writeFiles writes and removes files of a package as one edit, and keeps
// the edit in the journal, under a label. A file that the edit leaves as it
// was is neither written nor kept. A new edit empties what redo can do.
func writeFiles(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package, label string, writes map[string][]byte, removes []string) error {
	var step journalStep
	for _, file := range slices.Sorted(maps.Keys(writes)) {
		before, err := readText(pkg, file)
		if err != nil {
			return err
		}
		after := string(writes[file])
		if before != nil && *before == after {
			continue
		}
		if err := deps.WritePackageFile(ctx, pkg, file, writes[file]); err != nil {
			return fmt.Errorf("write %s: %w", file, err)
		}
		step.Files = append(step.Files, journalFile{File: file, Before: before, After: &after})
	}
	for _, file := range removes {
		before, err := readText(pkg, file)
		if err != nil {
			return err
		}
		if before == nil {
			continue
		}
		if err := deps.RemovePackageFile(ctx, pkg, file); err != nil {
			return err
		}
		step.Files = append(step.Files, journalFile{File: file, Before: before})
	}
	if len(step.Files) == 0 {
		return nil
	}
	j, err := readJournal(deps, ctx, pkg)
	if err != nil {
		return err
	}
	step.Label = label
	j.Undo = append(j.Undo, step)
	j.Redo = nil
	return saveJournal(deps, ctx, pkg, j)
}

// changedSince returns the first file of a step that does not hold what the
// step expects, or nothing when every file holds it.
func changedSince(pkg definitions.Package, step journalStep, after bool) (string, error) {
	for _, f := range step.Files {
		want := f.Before
		if after {
			want = f.After
		}
		now, err := readText(pkg, f.File)
		if err != nil {
			return "", err
		}
		if (now == nil) != (want == nil) || (now != nil && *now != *want) {
			return f.File, nil
		}
	}
	return "", nil
}

// putFiles writes each file of a step as it was before the step, or after
// it.
func putFiles(deps definitions.Dependencies, ctx context.Context, pkg definitions.Package, step journalStep, after bool) error {
	for _, f := range step.Files {
		text := f.Before
		if after {
			text = f.After
		}
		if text == nil {
			if err := deps.RemovePackageFile(ctx, pkg, f.File); err != nil {
				return err
			}
			continue
		}
		if dir := path.Dir(f.File); dir != "." {
			if err := deps.MakePackageFolder(ctx, pkg, dir); err != nil {
				return err
			}
		}
		if err := deps.WritePackageFile(ctx, pkg, f.File, []byte(*text)); err != nil {
			return fmt.Errorf("write %s: %w", f.File, err)
		}
	}
	return nil
}

// UndoEditArgs names the package whose last edit to take back.
type UndoEditArgs struct {
	Package definitions.Package
}

// UndoEdit takes back the last edit in the journal: it puts each file that
// the edit wrote back as it was before. When a file changed since the edit,
// such as in a text editor, the journal forgets every edit that undo could
// take back, since none of them can apply any more.
func UndoEdit(deps definitions.Dependencies, ctx context.Context, args UndoEditArgs) (EditResult, error) {
	j, err := readJournal(deps, ctx, args.Package)
	if err != nil {
		return EditResult{}, err
	}
	if len(j.Undo) == 0 {
		return EditResult{}, fmt.Errorf("%w: there is no edit to undo", ErrNotInJournal)
	}
	step := j.Undo[len(j.Undo)-1]
	changed, err := changedSince(args.Package, step, true)
	if err != nil {
		return EditResult{}, err
	}
	if changed != "" {
		j.Undo = nil
		if err := saveJournal(deps, ctx, args.Package, j); err != nil {
			return EditResult{}, err
		}
		return EditResult{}, fmt.Errorf("%w: %s changed since the edit %q, so undo cannot take it back", ErrNotInJournal, changed, step.Label)
	}
	if err := putFiles(deps, ctx, args.Package, step, false); err != nil {
		return EditResult{}, err
	}
	j.Undo = j.Undo[:len(j.Undo)-1]
	j.Redo = append(j.Redo, step)
	if err := saveJournal(deps, ctx, args.Package, j); err != nil {
		return EditResult{}, err
	}
	return checkAfterEdit(deps, ctx, args.Package)
}

// RedoEditArgs names the package whose last undone edit to do again.
type RedoEditArgs struct {
	Package definitions.Package
}

// RedoEdit does again the last edit that undo took back: it writes each file
// as the edit wrote it. When a file changed since the undo, the journal
// forgets what redo could do.
func RedoEdit(deps definitions.Dependencies, ctx context.Context, args RedoEditArgs) (EditResult, error) {
	j, err := readJournal(deps, ctx, args.Package)
	if err != nil {
		return EditResult{}, err
	}
	if len(j.Redo) == 0 {
		return EditResult{}, fmt.Errorf("%w: there is no edit to redo", ErrNotInJournal)
	}
	step := j.Redo[len(j.Redo)-1]
	changed, err := changedSince(args.Package, step, false)
	if err != nil {
		return EditResult{}, err
	}
	if changed != "" {
		j.Redo = nil
		if err := saveJournal(deps, ctx, args.Package, j); err != nil {
			return EditResult{}, err
		}
		return EditResult{}, fmt.Errorf("%w: %s changed since the edit %q was undone, so redo cannot do it again", ErrNotInJournal, changed, step.Label)
	}
	if err := putFiles(deps, ctx, args.Package, step, true); err != nil {
		return EditResult{}, err
	}
	j.Redo = j.Redo[:len(j.Redo)-1]
	j.Undo = append(j.Undo, step)
	if err := saveJournal(deps, ctx, args.Package, j); err != nil {
		return EditResult{}, err
	}
	return checkAfterEdit(deps, ctx, args.Package)
}

// DescribeJournalArgs names the package whose journal to describe.
type DescribeJournalArgs struct {
	Package definitions.Package
}

// DescribeJournalResult is what undo and redo can do: the label of each
// edit, the one that applies next first.
type DescribeJournalResult struct {
	Undo []string
	Redo []string
}

// DescribeJournal tells what undo and redo can do.
func DescribeJournal(deps definitions.Dependencies, ctx context.Context, args DescribeJournalArgs) (DescribeJournalResult, error) {
	j, err := readJournal(deps, ctx, args.Package)
	if err != nil {
		return DescribeJournalResult{}, err
	}
	labels := func(steps []journalStep) []string {
		out := []string{}
		for i := len(steps) - 1; i >= 0; i-- {
			out = append(out, steps[i].Label)
		}
		return out
	}
	return DescribeJournalResult{Undo: labels(j.Undo), Redo: labels(j.Redo)}, nil
}

// labelOperations names a batch of operations in a few words, such as
// "rename Book" or "addKind Novel and 2 more".
func labelOperations(ops []Operation) string {
	if len(ops) == 0 {
		return "edit"
	}
	first := strings.TrimSpace(string(ops[0].Op) + " " + ops[0].Name)
	if len(ops) == 1 {
		return first
	}
	return fmt.Sprintf("%s and %d more", first, len(ops)-1)
}
