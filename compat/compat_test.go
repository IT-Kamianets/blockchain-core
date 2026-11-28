package compat

import "testing"

func TestCheck(t *testing.T) {
	cases := []struct {
		name, version string
		ok            bool
	}{
		{CosmosSDK, "v0.55.1", true},
		{CosmosSDK, "0.55.9", true},
		{CosmosSDK, "v0.53.6", false},
		{CosmosSDK, "v0.54.5", false},
		{CometBFT, "v0.40.0", true},
		{CometBFT, "v0.38.21", false},
		{IBCGo, "v11.2.4", true},
		{IBCGo, "v10.4.0", false},
		{Ignite, "v30.0.0-rc.2", true},
		{Ignite, "v30.0.1", true},
		{Go, "go1.27.4", true},
		{Go, "go1.27", true},
		{Go, "1.27.0", true},
		{Go, "go1.26.11", false},
		{CosmosSDK, "not-a-version", false},
		{CosmosSDK, "", false},
		{"nope", "v1.0.0", false},
	}
	for _, c := range cases {
		if got := IsSupported(c.name, c.version); got != c.ok {
			t.Errorf("IsSupported(%q, %q) = %v, want %v (%v)", c.name, c.version, got, c.ok, Check(c.name, c.version))
		}
	}
}

func TestMatrixIsConsistent(t *testing.T) {
	for _, e := range Matrix {
		if err := Check(e.Name, e.Tested); err != nil {
			t.Errorf("tested version of %s is outside its own line: %v", e.Name, err)
		}
	}
}

func TestLookup(t *testing.T) {
	if _, ok := Lookup(CosmosSDK); !ok {
		t.Fatal("cosmos-sdk missing from the matrix")
	}
	if _, ok := Lookup("nope"); ok {
		t.Fatal("unexpected entry")
	}
}
