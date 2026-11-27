package denom

import (
	"strings"
	"testing"
)

const creator = "demo1qyqszqgpqyqszqgpqyqszqgpqyqszqgpqyqszqg"

func TestFactoryAndParse(t *testing.T) {
	d, err := Factory(creator, "gold")
	if err != nil {
		t.Fatal(err)
	}
	if d != "factory/"+creator+"/gold" {
		t.Errorf("denom = %q", d)
	}
	c, s, err := Parse(d)
	if err != nil || c != creator || s != "gold" {
		t.Errorf("Parse = %q %q %v", c, s, err)
	}
	if !IsFactory(d) {
		t.Error("IsFactory = false")
	}
}

func TestFactoryRejectsBadParts(t *testing.T) {
	cases := []struct{ creator, sub string }{
		{"", "gold"},
		{creator, ""},
		{creator, "go"},
		{creator, "1gold"},
		{creator, "go/ld"},
		{creator, "go-ld"},
		{creator, strings.Repeat("a", 45)},
		{"demo1/evil", "gold"},
		{"demo1 evil", "gold"},
		{strings.Repeat("a", 76), "gold"},
	}
	for _, c := range cases {
		if _, err := Factory(c.creator, c.sub); err == nil {
			t.Errorf("Factory(%q, %q) must fail", c.creator, c.sub)
		}
	}
}

func TestLongestDenomFitsSDKLimit(t *testing.T) {
	d, err := Factory(strings.Repeat("a", MaxCreatorLength), strings.Repeat("b", MaxSubdenomLength))
	if err != nil {
		t.Fatalf("longest allowed denom rejected: %v", err)
	}
	if len(d) > 128 {
		t.Errorf("length %d exceeds the SDK limit", len(d))
	}
}

func TestParseRejects(t *testing.T) {
	for _, bad := range []string{
		"", "udemo", "factory", "factory/a", "factory/a/b/c",
		"other/" + creator + "/gold",
		"factory/" + creator + "/go",
		"factory//gold",
	} {
		if _, _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) must fail", bad)
		}
		if IsFactory(bad) {
			t.Errorf("IsFactory(%q) must be false", bad)
		}
	}
}
