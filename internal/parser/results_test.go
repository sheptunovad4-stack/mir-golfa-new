package parser

import (
	"strings"
	"testing"
)

func TestReadResults(t *testing.T) {
	valid := `{"source":"test","tournament_id":1,"players":[{"external_id":"p1","first_name":"Тест","last_name":"Игрок","rounds":[{"round_number":1,"total_score":72,"holes":[{"hole_number":1,"par":4,"shots":4}]}]}]}`
	if f, err := ReadResults(strings.NewReader(valid)); err != nil || len(f.Players) != 1 {
		t.Fatalf("%+v %v", f, err)
	}
	for _, bad := range []string{valid + ` {}`, strings.Replace(valid, `"shots":4`, `"shots":0`, 1), strings.Replace(valid, `"tournament_id":1`, `"tournament_id":0`, 1)} {
		if _, err := ReadResults(strings.NewReader(bad)); err == nil {
			t.Errorf("принят неверный JSON: %s", bad)
		}
	}
}
