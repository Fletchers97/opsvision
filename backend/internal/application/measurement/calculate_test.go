package measurement

import (
	"errors"
	"math"
	"testing"

	domainmeasurement "github.com/Fletchers97/opsvision/backend/internal/domain/measurement"
	"github.com/Fletchers97/opsvision/backend/internal/domain/tank"
)

func TestCalculateMeasurement(t *testing.T) {
	input := CalculateMeasurementInput{
		Geometry: tank.VerticalCylinder{
			InternalHeightMM:   10_000,
			InternalDiameterMM: 2_523,
		},
		ReferenceHeightMM: 10_300,
		DistanceMM:        5_300,
	}

	got, err := CalculateMeasurement(input)
	if err != nil {
		t.Fatalf("CalculateMeasurement() error = %v", err)
	}

	if got.LiquidLevelMM != 5_000 {
		t.Errorf("LiquidLevelMM = %d, want 5000", got.LiquidLevelMM)
	}

	if math.Abs(got.VolumeLiters-24_997.374) > 0.01 {
		t.Errorf("VolumeLiters = %.3f, want approximately 24997.374", got.VolumeLiters)
	}

	if math.Abs(got.FillPercentage-50) > 0.000001 {
		t.Errorf("FillPercentage = %.6f, want 50", got.FillPercentage)
	}
}

func TestCalculateMeasurementRejectsInvalidRadarMeasurement(t *testing.T) {
	input := CalculateMeasurementInput{
		Geometry: tank.VerticalCylinder{
			InternalHeightMM:   10_000,
			InternalDiameterMM: 2_523,
		},
		ReferenceHeightMM: 9_900,
		DistanceMM:        3_000,
	}

	_, err := CalculateMeasurement(input)

	if !errors.Is(err, domainmeasurement.ErrInvalidRadarMeasurement) {
		t.Fatalf("error = %v, want ErrInvalidRadarMeasurement", err)
	}
}

func TestCalculateMeasurementRejectsInvalidTankGeometry(t *testing.T) {
	input := CalculateMeasurementInput{
		Geometry: tank.VerticalCylinder{
			InternalHeightMM:   10_000,
			InternalDiameterMM: 0,
		},
		ReferenceHeightMM: 10_300,
		DistanceMM:        5_300,
	}

	_, err := CalculateMeasurement(input)

	if !errors.Is(err, tank.ErrInvalidGeometry) {
		t.Fatalf("error = %v, want ErrInvalidGeometry", err)
	}
}
