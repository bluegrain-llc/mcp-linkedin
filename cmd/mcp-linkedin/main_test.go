package main

import (
	"context"
	"testing"
)

func TestCLIRejectsUnknownCommandsAndInvalidAliases(t *testing.T) {
	for _, args := range [][]string{{"unknown"}, {"auth"}, {"auth", "stage", "--account", "../outside"}, {"auth", "login", "--account", "../outside"}, {"serve", "--unknown"}, {"catalog", "--kind", "unknown"}} {
		if err := run(context.Background(), args); err == nil {
			t.Fatalf("invalid arguments accepted: %v", args)
		}
	}
}
