// Copyright © 2026 Ping Identity Corporation

package version

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name             string
		versionString    string
		wantVersion      SupportedVersion
		wantErrorCount   int
		wantWarningCount int
	}{
		{name: "known patch", versionString: "12.3.6", wantVersion: PingFederate1236},
		{name: "major minor", versionString: "12.3", wantVersion: PingFederate1236},
		{name: "unlisted CDI-1632 patch", versionString: "12.3.8", wantVersion: PingFederate1236},
		{name: "unlisted 12.2 patch", versionString: "12.2.99", wantVersion: PingFederate1228},
		{name: "unlisted 13.0 patch", versionString: "13.0.99", wantVersion: PingFederate1304},
		{name: "unlisted 13.1 patch", versionString: "13.1.99", wantVersion: PingFederate1311},
		{name: "unsupported major minor", versionString: "12.4.0", wantErrorCount: 1},
		{name: "empty", versionString: "", wantErrorCount: 1},
		{name: "one segment", versionString: "12", wantErrorCount: 1},
		{name: "four segments", versionString: "12.3.6.0", wantErrorCount: 1},
		{name: "non numeric", versionString: "invalid", wantErrorCount: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotVersion, diags := Parse(tt.versionString)
			if gotVersion != tt.wantVersion {
				t.Errorf("Parse(%q) = %q, want %q", tt.versionString, gotVersion, tt.wantVersion)
			}
			if gotErrorCount := len(diags.Errors()); gotErrorCount != tt.wantErrorCount {
				t.Errorf("Parse(%q) returned %d errors, want %d: %v", tt.versionString, gotErrorCount, tt.wantErrorCount, diags.Errors())
			}
			if gotWarningCount := diags.WarningsCount(); gotWarningCount != tt.wantWarningCount {
				t.Errorf("Parse(%q) returned %d warnings, want %d: %v", tt.versionString, gotWarningCount, tt.wantWarningCount, diags.Warnings())
			}
		})
	}
}

func TestNormalizeUnrecognizedPatchFailureWarns(t *testing.T) {
	normalizedVersion, diags := normalizeUnrecognizedPatch("12.4.8", "12.4.0")
	if normalizedVersion != "12.4.0" {
		t.Errorf("normalizeUnrecognizedPatch returned %q, want %q", normalizedVersion, "12.4.0")
	}
	if len(diags.Errors()) != 1 {
		t.Fatalf("normalizeUnrecognizedPatch returned %d errors, want 1: %v", len(diags.Errors()), diags.Errors())
	}
	if diags.WarningsCount() != 1 {
		t.Fatalf("normalizeUnrecognizedPatch returned %d warnings, want 1: %v", diags.WarningsCount(), diags.Warnings())
	}

	warning := diags.Warnings()[0]
	if warning.Summary() != "Unrecognized PingFederate patch version in 'product_version' field or 'PINGFEDERATE_PROVIDER_PRODUCT_VERSION' environment variable" {
		t.Errorf("unexpected warning summary: %q", warning.Summary())
	}
	if !strings.Contains(warning.Detail(), "PingFederate patch version '12.4.8' is not recognized") ||
		!strings.Contains(warning.Detail(), "latest patch version supported by the provider: '12.4.0'") {
		t.Errorf("warning did not retain the configured and normalized versions: %q", warning.Detail())
	}
}

func TestCompareParsedUnlistedPatch(t *testing.T) {
	parsedVersion, diags := Parse("12.3.8")
	if diags.HasError() {
		t.Fatalf("Parse returned unexpected errors: %v", diags.Errors())
	}

	compare, err := Compare(parsedVersion, PingFederate1230)
	if err != nil {
		t.Fatalf("Compare returned an unexpected error: %v", err)
	}
	if compare <= 0 {
		t.Fatalf("Compare(%q, %q) = %d, want a positive result", parsedVersion, PingFederate1230, compare)
	}
}
