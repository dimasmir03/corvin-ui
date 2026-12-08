package service

import "testing"

func TestParseAndCompareVersion(t *testing.T) {
	current, err := parseVersion("v1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	newer, err := parseVersion("v1.1.0")
	if err != nil {
		t.Fatal(err)
	}
	if newer.compare(current) <= 0 {
		t.Fatalf("expected v1.1.0 to be newer than v1.0.0")
	}
}

func TestParseVersionRejectsInvalidTag(t *testing.T) {
	if _, err := parseVersion("latest"); err == nil {
		t.Fatal("expected invalid tag to be rejected")
	}
}
