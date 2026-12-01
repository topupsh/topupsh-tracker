// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package creditadmin

// errstr is a constant error: its sentinel errors are consts that cannot be
// reassigned, and two of them are equal when their text is.
type errstr string

// Error returns the error's text.
func (e errstr) Error() string {
	return string(e)
}
