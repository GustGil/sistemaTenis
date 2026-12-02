package models

import (
	"reflect"
	"testing"
)

func TestNormalizeModalityAndModalities(t *testing.T) {
	if got := NormalizeModality("Corrida de Rua"); got != ModalityRoadRunning {
		t.Fatalf("expected %q, got %q", ModalityRoadRunning, got)
	}
	if got := NormalizeModality("Trail"); got != ModalityTrailRunning {
		t.Fatalf("expected %q, got %q", ModalityTrailRunning, got)
	}
	if got := NormalizeModality("Basquete"); got != ModalityBasketball {
		t.Fatalf("expected %q, got %q", ModalityBasketball, got)
	}
	if got := NormalizeModality("unknown_sport"); got != "" {
		t.Fatalf("expected empty slug for unknown sport, got %q", got)
	}

	gotList := NormalizeModalities([]string{"Corrida", "road_running", "Vôlei", "invalid"})
	wantList := []string{ModalityRoadRunning, ModalityVolleyball}
	if !reflect.DeepEqual(gotList, wantList) {
		t.Fatalf("expected %v, got %v", wantList, gotList)
	}
}
