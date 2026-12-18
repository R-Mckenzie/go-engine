package main

import "testing"

func TestEmbeddedAssets(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := checkAssets(); err != nil {
		t.Fatal(err)
	}
}
