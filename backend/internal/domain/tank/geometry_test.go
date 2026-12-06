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
