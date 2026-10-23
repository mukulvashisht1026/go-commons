package commons

import (
	"reflect"
	"testing"
)

func TestUniqueStrings(t *testing.T) {
	input := []string{"b", "a", "b", "", "a"}
	got := UniqueStrings(input)
	if !reflect.DeepEqual(got, []string{"b", "a", ""}) {
		t.Fatalf("order or duplicate handling wrong: %q", got)
	}
	got[0] = "changed"
	if input[0] != "b" {
		t.Fatal("result aliases input")
	}
	if len(UniqueStrings(nil)) != 0 {
		t.Fatal("nil input should produce empty result")
	}
}
