package measurement

import (
	"errors"
	"testing"
)

func TestCalculateLiquidLevel(t *testing.T) {
	tests := []struct {
		name              string
		referenceHeightMM int64
		distanceMM        int64
		tankHeightMM      int64
		wantLevelMM       int64
		wantErr           bool
	}{
		{
			name:              "normal measurement",
			referenceHeightMM: 10_300,
			distanceMM:        3_300,
			tankHeightMM:      10_000,
			wantLevelMM:       7_000,
		},
		{
			name:              "empty tank",
			referenceHeightMM: 10_300,
			distanceMM:        10_300,
			tankHeightMM:      10_000,
			wantLevelMM:       0,
		},
		{
			name:              "full tank",
			referenceHeightMM: 10_300,
			distanceMM:        300,
			tankHeightMM:      10_000,
			wantLevelMM:       10_000,
		},
		{
			name:              "liquid level above tank",
			referenceHeightMM: 10_300,
			distanceMM:        200,
			tankHeightMM:      10_000,
			wantErr:           true,
		},
		{
			name:              "negative distance",
			referenceHeightMM: 10_300,
			distanceMM:        -1,
			tankHeightMM:      10_000,
			wantErr:           true,
		},
		{
			name:              "invalid radar calibration",
			referenceHeightMM: 9_900,
			distanceMM:        3_000,
			tankHeightMM:      10_000,
			wantErr:           true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CalculateLiquidLevel(
				tt.referenceHeightMM,
				tt.distanceMM,
				tt.tankHeightMM,
			)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidRadarMeasurement) {
					t.Fatalf(
						"error = %v, want ErrInvalidRadarMeasurement",
						err,
					)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.wantLevelMM {
				t.Errorf(
					"level = %d mm, want %d mm",
					got,
					tt.wantLevelMM,
				)
			}
		})
	}
}
