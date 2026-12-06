package measurement

import (
	domainmeasurement "github.com/Fletchers97/opsvision/backend/internal/domain/measurement"
	"github.com/Fletchers97/opsvision/backend/internal/domain/tank"
)

// CalculateMeasurementInput contains the data required to calculate
// a radar measurement.
type CalculateMeasurementInput struct {
	Geometry          tank.VerticalCylinder
	ReferenceHeightMM int64
	DistanceMM        int64
}

// CalculateMeasurementResult contains the calculated tank values.
type CalculateMeasurementResult struct {
	LiquidLevelMM  int64
	VolumeLiters   float64
	FillPercentage float64
}

// CalculateMeasurement orchestrates domain calculations for one radar reading.
func CalculateMeasurement(input CalculateMeasurementInput) (CalculateMeasurementResult, error) {
	// Step 1: Calculate liquid height from the radar measurement.
	liquidLevelMM, err := domainmeasurement.CalculateLiquidLevel(
		input.ReferenceHeightMM,
		input.DistanceMM,
		input.Geometry.InternalHeightMM,
	)
	if err != nil {
		return CalculateMeasurementResult{}, err
	}

	// Step 2: Calculate liquid volume and fill percentage.
	metrics, err := input.Geometry.CalculateMetrics(liquidLevelMM)
	if err != nil {
		return CalculateMeasurementResult{}, err
	}

	return CalculateMeasurementResult{
		LiquidLevelMM:  liquidLevelMM,
		VolumeLiters:   metrics.VolumeLiters,
		FillPercentage: metrics.FillPercentage,
	}, nil

}
