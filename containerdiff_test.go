package containerdiff

import "testing"

func TestToSet(t *testing.T) {
	s := ToSet([]string{"a", "b", "c"})
	if len(s) != 3 {
		t.Errorf("expected 3 items, got %d", len(s))
	}
}

func TestSetDiff(t *testing.T) {
	a := map[string]bool{"x": true, "y": true, "z": true}
	b := map[string]bool{"x": true}
	diff := SetDiff(a, b)
	if len(diff) != 2 {
		t.Errorf("expected 2 diff items, got %d", len(diff))
	}
}

func TestMapKeys(t *testing.T) {
	m := map[string]string{"k1": "v1", "k2": "v2"}
	keys := MapKeys(m)
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
}
