package tank

import (
	"errors"
	"math"
	"testing"
)

func TestGeometricCapacityLiters(t *testing.T) {
	geometry := VerticalCylinder{
		InternalHeightMM:   10_000,
		InternalDiameterMM: 2_523,
	}

	got, err := geometry.GeometricCapacityLiters()
	if err != nil {
		t.Fatalf("GeometricCapacityLiters() error = %v", err)
	}
	if got < 49_900 || got > 50_100 {
		t.Fatalf("capacity = %.3f L, want approximately 50,000 L", got)
	}
}

func TestVolumeAtLiquidHeightLiters(t *testing.T) {
	geometry := VerticalCylinder{
		InternalHeightMM:   10_000,
		InternalDiameterMM: 2_523,
	}

	capacity, err := geometry.GeometricCapacityLiters()
	if err != nil {
		t.Fatalf("GeometricCapacityLiters() error = %v", err)
	}

	got, err := geometry.VolumeAtLiquidHeightLiters(7_000)
	if err != nil {
		t.Fatalf("VolumeAtLiquidHeightLiters() error = %v", err)
	}
	want := capacity * 0.7
	if math.Abs(got-want) > 0.001 {
		t.Fatalf("volume = %.3f L, want %.3f L", got, want)
	}
}

func TestVolumeAtLiquidHeightRejectsOutOfRangeLevel(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 10_000, InternalDiameterMM: 2_523}

	_, err := geometry.VolumeAtLiquidHeightLiters(10_001)
	if !errors.Is(err, ErrInvalidLiquidLevel) {
		t.Fatalf("error = %v, want ErrInvalidLiquidLevel", err)
	}
}

func TestFillPercentage(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 10_000, InternalDiameterMM: 2_523}

	got, err := geometry.FillPercentage(7_000)
	if err != nil {
		t.Fatalf("FillPercentage() error = %v", err)
	}
	if math.Abs(got-70) > 0.000001 {
		t.Fatalf("fill percentage = %.6f, want 70", got)
	}
}

func TestValidateRejectsNonPositiveDimensions(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 0, InternalDiameterMM: 2_523}

	if err := geometry.Validate(); !errors.Is(err, ErrInvalidGeometry) {
		t.Fatalf("Validate() error = %v, want ErrInvalidGeometry", err)
	}
}

func TestGeometricCapacityRejectsInvalidGeometry(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 10_000, InternalDiameterMM: 0}

	_, err := geometry.GeometricCapacityLiters()
	if !errors.Is(err, ErrInvalidGeometry) {
		t.Fatalf("GeometricCapacityLiters() error = %v, want ErrInvalidGeometry", err)
	}
}

func TestVolumeAtLiquidHeightRejectsNegativeLevel(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 10_000, InternalDiameterMM: 2_523}

	_, err := geometry.VolumeAtLiquidHeightLiters(-1)
	if !errors.Is(err, ErrInvalidLiquidLevel) {
		t.Fatalf("VolumeAtLiquidHeightLiters() error = %v, want ErrInvalidLiquidLevel", err)
	}
}

func TestVolumeAtLiquidHeightRejectsInvalidGeometry(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 10_000, InternalDiameterMM: 0}

	_, err := geometry.VolumeAtLiquidHeightLiters(1_000)
	if !errors.Is(err, ErrInvalidGeometry) {
		t.Fatalf("VolumeAtLiquidHeightLiters() error = %v, want ErrInvalidGeometry", err)
	}
}

func TestFillPercentageRejectsOutOfRangeLevel(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 10_000, InternalDiameterMM: 2_523}

	_, err := geometry.FillPercentage(10_001)
	if !errors.Is(err, ErrInvalidLiquidLevel) {
		t.Fatalf("FillPercentage() error = %v, want ErrInvalidLiquidLevel", err)
	}
}

func TestFillPercentageRejectsInvalidGeometry(t *testing.T) {
	geometry := VerticalCylinder{InternalHeightMM: 0, InternalDiameterMM: 2_523}

	_, err := geometry.FillPercentage(1_000)
	if !errors.Is(err, ErrInvalidGeometry) {
		t.Fatalf("FillPercentage() error = %v, want ErrInvalidGeometry", err)
	}
}

func TestCalculateMetrics(t *testing.T) {
	geometry := VerticalCylinder{
		InternalHeightMM:   10_000,
		InternalDiameterMM: 2_523,
	}

	tests := []struct {
		name               string
		geometry           VerticalCylinder
		liquidLevelMM      int64
		wantVolumeLiters   float64
		wantFillPercentage float64
		wantErr            error
	}{
		{
			name:               "normal measurement",
			geometry:           geometry,
			liquidLevelMM:      7_000,
			wantVolumeLiters:   34_996.3235,
			wantFillPercentage: 70,
		},
		{
			name:               "empty tank",
			geometry:           geometry,
			liquidLevelMM:      0,
			wantVolumeLiters:   0,
			wantFillPercentage: 0,
		},
		{
			name:               "full tank",
			geometry:           geometry,
			liquidLevelMM:      10_000,
			wantVolumeLiters:   49_994.7479,
			wantFillPercentage: 100,
		},
		{
			name:          "negative liquid level",
			geometry:      geometry,
			liquidLevelMM: -1,
			wantErr:       ErrInvalidLiquidLevel,
		},
		{
			name:          "liquid level above tank",
			geometry:      geometry,
			liquidLevelMM: 10_001,
			wantErr:       ErrInvalidLiquidLevel,
		},
		{
			name: "invalid tank geometry",
			geometry: VerticalCylinder{
				InternalHeightMM:   0,
				InternalDiameterMM: 2_523,
			},
			liquidLevelMM: 1_000,
			wantErr:       ErrInvalidGeometry,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.geometry.CalculateMetrics(tt.liquidLevelMM)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("CalculateMetrics() error = %v", err)
			}

			if math.Abs(got.VolumeLiters-tt.wantVolumeLiters) > 0.001 {
				t.Errorf(
					"VolumeLiters = %.4f, want %.4f",
					got.VolumeLiters,
					tt.wantVolumeLiters,
				)
			}

			if math.Abs(got.FillPercentage-tt.wantFillPercentage) > 0.000001 {
				t.Errorf(
					"FillPercentage = %.6f, want %.6f",
					got.FillPercentage,
					tt.wantFillPercentage,
				)
			}
		})
	}
}
