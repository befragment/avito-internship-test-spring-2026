package uuidgen

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUUIDGenerator_New(t *testing.T) {
	t.Parallel()

	g := NewUUIDGenerator()
	s := g.New()

	require.NotEmpty(t, s)
	_, err := uuid.Parse(s)
	require.NoError(t, err, "New() must return a valid UUID string")

	// Two calls should almost always differ (UUID v4 randomness).
	s2 := g.New()
	assert.NotEqual(t, s, s2)
}
