package database

import (
	"os"
	"testing"
)

func TestMissingURL(t *testing.T) {
	if _, err := Open(t.Context(), ""); err == nil {
		t.Fatal("accepted empty URL")
	}
}
func TestRestart(t *testing.T) {
	url := os.Getenv("PRESSDESK_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires disposable PostgreSQL")
	}
	for range 2 {
		db, err := Open(t.Context(), url)
		if err != nil {
			t.Fatal(err)
		}
		if err = db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
