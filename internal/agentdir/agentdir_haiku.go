// Copyright Amazon.com, Inc. or its affiliates. All Rights Reserved.
// SPDX-License-Identifier: MIT

//go:build haiku

package agentdir

// Haiku has no /opt, and /boot/system outside non-packaged/ and settings/ is
// a read-only package filesystem. non-packaged/ is writable and survives
// reboots, so the agent keeps its usual layout there.
const Unix = "/boot/system/non-packaged/amazon-cloudwatch-agent"
