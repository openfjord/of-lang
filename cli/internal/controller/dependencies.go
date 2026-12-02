// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"github.com/openfjord/of-lang/cli/internal/dal"
	"github.com/openfjord/of-lang/cli/internal/model"
)

// dependencies binds the ports of the model to the data access layer.
func dependencies() model.Dependencies {
	return model.Dependencies{
		ReadFile:      dal.ReadFile,
		ReadDir:       dal.ReadDir,
		Exists:        dal.Exists,
		Abs:           dal.Abs,
		IsFile:        dal.IsFile,
		WriteFile:     dal.WriteFile,
		MakeDir:       dal.MakeDir,
		DefaultAuthor: dal.DefaultAuthor,
	}
}
