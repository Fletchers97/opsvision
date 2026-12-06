package measurement

import (
	"errors"
	"testing"
)

func TestCalculateLiquidLevel(t *testing.T) {
	got, err := CalculateLiquidLevel(10_300, 3_300, 10_000)
	if err != nil {
		t.Fatalf("CalculateLiquidLevel() error = %v", err)
	}
	if got != 7_000 {
		t.Fatalf("level = %d mm, want 7000 mm", got)
	}
}

func TestCalculateLiquidLevelRejectsLevelAboveTank(t *testing.T) {
	_, err := CalculateLiquidLevel(10_300, 200, 10_000)
	if !errors.Is(err, ErrInvalidRadarMeasurement) {
		t.Fatalf("error = %v, want ErrInvalidRadarMeasurement", err)
	}
}

func TestCalculateLiquidLevelRejectsNegativeDistance(t *testing.T) {
	_, err := CalculateLiquidLevel(10_300, -1, 10_000)
	if !errors.Is(err, ErrInvalidRadarMeasurement) {
		t.Fatalf("error = %v, want ErrInvalidRadarMeasurement", err)
	}
}

func TestCalculateLiquidLevelRejectsBadCalibration(t *testing.T) {
	_, err := CalculateLiquidLevel(9_900, 3_000, 10_000)
	if !errors.Is(err, ErrInvalidRadarMeasurement) {
		t.Fatalf("error = %v, want ErrInvalidRadarMeasurement", err)
	}
}
