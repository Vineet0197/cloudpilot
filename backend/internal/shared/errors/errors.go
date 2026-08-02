/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package errors

import stderrors "errors"

var ErrNotFound = stderrors.New("not found")
var ErrAlreadyExists = stderrors.New("already exists")
