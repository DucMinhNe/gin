package binding

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type nilPtrValidation struct {
	Value int `binding:"required"`
}

// TestValidateStructTypedNilPointer documents that ValidateStruct must honour
// its contract ("it should never panic") when it receives a typed nil pointer,
// which happens for example when a JSON array like [null, {...}] is bound into
// a []*T slice.
func TestValidateStructTypedNilPointer(t *testing.T) {
	require.NotPanics(t, func() {
		require.NoError(t, validate((*structNoValidationValues)(nil)))
	})
	require.NotPanics(t, func() {
		require.NoError(t, validate((*int)(nil)))
	})
	require.NotPanics(t, func() {
		require.NoError(t, validate([]*nilPtrValidation{nil, {Value: 1}}))
	})
	require.Error(t, validate(&nilPtrValidation{}))
}
