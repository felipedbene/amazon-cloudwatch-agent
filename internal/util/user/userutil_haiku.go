// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

//go:build haiku

package user

import (
	"fmt"
	"os/user"
)

// ChangeUser on Haiku: the system runs every process as one user, so
// run_as_user can only name that user (or "root", the agent's default).
// Anything else is refused instead of half-switching.
func ChangeUser(runAsUser string) (string, error) {
	if runAsUser == "" || runAsUser == "root" {
		return "root", nil
	}
	cur, err := user.Current()
	if err == nil && cur.Username == runAsUser {
		return runAsUser, nil
	}
	return runAsUser, fmt.Errorf("run_as_user %q is not supported on Haiku: the agent runs as the current user", runAsUser)
}
