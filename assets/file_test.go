package assets

import (
	"testing"
)

func TestDataReturnsEmbeddedJSON(t *testing.T) {
	data := Data()
	if len(data) == 0 {
		t.Fatal("expected embedded gitignore data")
	}
}
