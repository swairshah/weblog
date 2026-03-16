package srv

import (
	"testing"
)

func TestNew(t *testing.T) {
	dbPath := t.TempDir() + "/test.db"
	s, err := New(dbPath, "test")
	if err != nil {
		t.Fatal(err)
	}
	if s.DB == nil {
		t.Fatal("expected DB to be set")
	}
}
