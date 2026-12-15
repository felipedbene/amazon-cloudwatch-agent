// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToValidOs(t *testing.T) {
	for in, want := range map[string]string{
		"linux":   OS_TYPE_LINUX,
		"Linux":   OS_TYPE_LINUX,
		"windows": OS_TYPE_WINDOWS,
		"darwin":  OS_TYPE_DARWIN,
		"haiku":   OS_TYPE_LINUX,
		"Haiku":   OS_TYPE_LINUX,
	} {
		assert.Equal(t, want, ToValidOs(in), in)
	}
	assert.Panics(t, func() { ToValidOs("plan9") })
}
