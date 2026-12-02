// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"time"
)

// DefaultAuthor is the author that git knows, or else the user's login.
func DefaultAuthor(ctx context.Context) string {
	ask := func(key string) string {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "git", "config", "--get", key).Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(out))
	}
	name, email := ask("user.name"), ask("user.email")
	switch {
	case name != "" && email != "":
		return name + " <" + email + ">"
	case name != "":
		return name
	default:
		return os.Getenv("USER")
	}
}
