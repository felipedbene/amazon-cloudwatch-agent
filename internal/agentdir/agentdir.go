// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

//go:build !haiku

// Package agentdir holds the agent's install directory on Unix-like systems,
// the root of bin/, etc/, logs/ and var/. It has no imports so that any
// package (tool/paths, the translator, internal/util/user) can use it.
package agentdir

const Unix = "/opt/aws/amazon-cloudwatch-agent"
