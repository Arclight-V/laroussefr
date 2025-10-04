package conjugation

import (
	"fmt"
	"testing"
)

// TestNew tests New on various words.
func TestNew(t *testing.T) {
	words := []string{
		"étudier",
	}

	for _, w := range words {
		fmt.Print(w, "\t")

		got, err := New(w)
		if err != nil {
			t.Fatal(err)
		}

		fmt.Print(got)

	}
}
