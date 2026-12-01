// Copyright 2026 Contextual, Inc. https://topup.sh
// This notice may not be modified or removed.
// SPDX-License-Identifier: AGPL-3.0-only

package creditadmin

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestErrstr(t *testing.T) {
	const err errstr = "boom"

	assert.EqualError(t, err, "boom")
	assert.True(t, errors.Is(fmt.Errorf("wrapped: %w", err), err))
	assert.False(t, errors.Is(err, errors.New("boom")))
}
