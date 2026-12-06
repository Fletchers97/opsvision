// Package measurement contains domain rules for interpreting sensor measurements.
package measurement

import (
	"errors"
	"fmt"
)

var ErrInvalidRadarMeasurement = errors.New("invalid radar measurement")

// CalculateLiquidLevel derives the liquid height from the sensor's calibrated
// reference height and its measured distance to the liquid surface.
//
// The MVP assumes a top-mounted radar reference point at or above the tank's
// internal top datum. All dimensions are in millimetres.
func CalculateLiquidLevel(referenceHeightMM, distanceMM, tankHeightMM int64) (int64, error) {
	if referenceHeightMM <= 0 || distanceMM < 0 || tankHeightMM <= 0 {
		return 0, fmt.Errorf("%w: dimensions must be positive and distance cannot be negative", ErrInvalidRadarMeasurement)
	}
	if referenceHeightMM < tankHeightMM {
		return 0, fmt.Errorf("%w: radar reference height (%d mm) is below tank internal height (%d mm)", ErrInvalidRadarMeasurement, referenceHeightMM, tankHeightMM)
	}

	liquidLevelMM := referenceHeightMM - distanceMM
	if liquidLevelMM < 0 || liquidLevelMM > tankHeightMM {
		return 0, fmt.Errorf("%w: calculated liquid level %d mm is outside tank height %d mm", ErrInvalidRadarMeasurement, liquidLevelMM, tankHeightMM)
	}

	return liquidLevelMM, nil
}
