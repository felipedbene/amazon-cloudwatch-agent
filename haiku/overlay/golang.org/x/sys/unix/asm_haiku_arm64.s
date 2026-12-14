// Copyright 2026 The DeBeOS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build haiku && arm64 && gc

#include "textflag.h"

// libroot calls go through the standard library's sysvicall6, which is
// implemented in runtime/syscall_haiku.go (as on Solaris).

TEXT ·sysvicall6(SB),NOSPLIT,$0-88
	JMP	syscall·sysvicall6(SB)
