package main

import (
	"strings"
	"testing"
)

func TestExperimentalMapHasNoReleaseLink(t *testing.T) {
	table := mainBlock("owner/repo", []mapMeta{{dir: "release"}, {dir: "preview", experimental: true}})
	if strings.Contains(table, "preview.zip") || !strings.Contains(table, "preview/#build-it") || !strings.Contains(table, "release.zip") {
		t.Fatalf("wrong download links in %s", table)
	}
}
