package hitokoto

import "testing"

func TestValidCategory(t *testing.T) {
	if !validCategory("a") || !validCategory("l") {
		t.Fatal("expected a and l to be valid categories")
	}
	if validCategory("") || validCategory("z") || validCategory("A") {
		t.Fatal("expected empty, z and A to be invalid categories")
	}
}

func TestResolveURL(t *testing.T) {
	got := resolveURL("./sentences/a.json")
	want := cdnRoot + "/sentences/a.json"
	if got != want {
		t.Fatalf("resolveURL = %q, want %q", got, want)
	}
}
