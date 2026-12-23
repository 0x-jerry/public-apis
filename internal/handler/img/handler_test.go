package img

import "testing"

func TestPickImageIsDeterministic(t *testing.T) {
	images := []string{"a", "b", "c"}

	first := pickImage(images, "abc")
	if second := pickImage(images, "abc"); second != first {
		t.Fatalf("pickImage(abc) = %q then %q", first, second)
	}
	if pickImage(images, "") == "" {
		t.Fatal("empty id returned empty image")
	}
}
