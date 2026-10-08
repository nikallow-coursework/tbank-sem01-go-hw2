package game

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrPositionOutOfBounds(t *testing.T) {
	t.Parallel()

	position := Position{Row: -1, Col: 4}
	err := NewErrPositionOutOfBounds(position, 4)

	var bounds ErrPositionOutOfBounds
	if !errors.As(err, &bounds) {
		t.Fatalf("expected ErrPositionOutOfBounds; got %T", err)
	}
	if bounds.Position != position || bounds.Size != 4 {
		t.Fatalf("incorrect error context: %+v", bounds)
	}

	want := "position (-1,4) is outside 4x4 board"
	if got := err.Error(); got != want {
		t.Fatalf("Error() = %q; want %q", got, want)
	}

	wrapped := fmt.Errorf("read cell: %w", err)

	var extracted ErrPositionOutOfBounds
	if !errors.As(wrapped, &extracted) || extracted != bounds {
		t.Fatalf("error context was lost after wrapping: %v", wrapped)
	}
}
