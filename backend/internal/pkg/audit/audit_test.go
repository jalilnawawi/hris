package audit

import (
	"encoding/json"
	"testing"
)

func TestSanitize(t *testing.T) {
	type user struct {
		ID       string `json:"id"`
		Password string `json:"password"`
	}
	raw, err := sanitize(user{ID: "u1", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	if _, ok := m["password"]; ok || m["id"] != "u1" {
		t.Errorf("sanitize = %s", raw)
	}

	if raw, _ := sanitize(nil); raw != nil {
		t.Errorf("nil snapshot harus NULL, got %s", raw)
	}
	if raw, _ := sanitize(map[string]int{"updatedCount": 3}); string(raw) != `{"updatedCount":3}` {
		t.Errorf("ringkasan massal = %s", raw)
	}
}
