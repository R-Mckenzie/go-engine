package main

import (
	"testing"

	"github.com/R-Mckenzie/go-engine/internal/dungeon"
)

func TestEmbeddedAssets(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := dungeon.CheckAssets(gameFiles); err != nil {
		t.Fatal(err)
	}
}
