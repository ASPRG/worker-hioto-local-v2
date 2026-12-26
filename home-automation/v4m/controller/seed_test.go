package main

import "testing"

func TestExampleDataIsSeededOnlyOnRequest(t *testing.T) {
	db := testDB(t)

	seedIfEmpty(db, false)
	if n := db.countDevices(); n != 0 {
		t.Fatalf("%d devices seeded without -seed", n)
	}

	seedIfEmpty(db, true)
	if db.countDevices() == 0 {
		t.Fatal("-seed loaded nothing")
	}
}
