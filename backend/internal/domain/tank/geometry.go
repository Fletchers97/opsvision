// Package tank contains domain rules for tank geometry and liquid volume.
package tank

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrInvalidGeometry    = errors.New("invalid tank geometry")
	ErrInvalidLiquidLevel = errors.New("liquid level is outside tank geometry")
)

// VerticalCylinder describes the internal geometry of a vertical cylindrical tank.
// All dimensions are stored in millimetres to avoid unit ambiguity at the domain boundary.
type VerticalCylinder struct {
	InternalHeightMM   int64
	InternalDiameterMM int64
}

// LiquidMetrics contains calculated values for the liquid inside a tank.
type LiquidMetrics struct {
	VolumeLiters   float64
	FillPercentage float64
}

// Validate checks that the geometry has positive internal dimensions.
func (g VerticalCylinder) Validate() error {
	if g.InternalHeightMM <= 0 || g.InternalDiameterMM <= 0 {
		return fmt.Errorf("%w: height and diameter must be positive", ErrInvalidGeometry)
	}
	return nil
}

// GeometricCapacityLiters returns the theoretical geometric capacity of the cylinder.
// One litre is exactly 1,000,000 cubic millimetres.
func (g VerticalCylinder) GeometricCapacityLiters() (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}

	radiusMM := float64(g.InternalDiameterMM) / 2
	heightMM := float64(g.InternalHeightMM)
	volumeMM3 := math.Pi * radiusMM * radiusMM * heightMM

	return volumeMM3 / 1_000_000, nil
}

// CalculateMetrics calculates liquid volume and fill percentage
// after validating the tank geometry and liquid level.
func (g VerticalCylinder) CalculateMetrics(liquidLevelMM int64) (LiquidMetrics, error) {
	if err := g.Validate(); err != nil {
		return LiquidMetrics{}, err
	}

	if liquidLevelMM < 0 || liquidLevelMM > g.InternalHeightMM {
		return LiquidMetrics{}, fmt.Errorf(
			"%w: level=%d mm, tank height=%d mm",
			ErrInvalidLiquidLevel,
			liquidLevelMM,
			g.InternalHeightMM,
		)
	}

	radiusMM := float64(g.InternalDiameterMM) / 2
	heightMM := float64(liquidLevelMM)
	volumeMM3 := math.Pi * radiusMM * radiusMM * heightMM

	return LiquidMetrics{
		VolumeLiters:   volumeMM3 / 1_000_000,
		FillPercentage: float64(liquidLevelMM) / float64(g.InternalHeightMM) * 100,
	}, nil
}

// VolumeAtLiquidHeightLiters returns the liquid volume at the supplied height.
func (g VerticalCylinder) VolumeAtLiquidHeightLiters(liquidLevelMM int64) (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	if liquidLevelMM < 0 || liquidLevelMM > g.InternalHeightMM {
		return 0, fmt.Errorf("%w: level=%d mm, tank height=%d mm", ErrInvalidLiquidLevel, liquidLevelMM, g.InternalHeightMM)
	}

	radiusMM := float64(g.InternalDiameterMM) / 2
	heightMM := float64(liquidLevelMM)
	volumeMM3 := math.Pi * radiusMM * radiusMM * heightMM

	return volumeMM3 / 1_000_000, nil
}

// FillPercentage returns the liquid height as a percentage of internal tank height.
// For this MVP's vertical cylinder, a constant cross-section means height percentage
// is also volume percentage.
func (g VerticalCylinder) FillPercentage(liquidLevelMM int64) (float64, error) {
	if err := g.Validate(); err != nil {
		return 0, err
	}
	if liquidLevelMM < 0 || liquidLevelMM > g.InternalHeightMM {
		return 0, fmt.Errorf("%w: level=%d mm, tank height=%d mm", ErrInvalidLiquidLevel, liquidLevelMM, g.InternalHeightMM)
	}

	return float64(liquidLevelMM) / float64(g.InternalHeightMM) * 100, nil
}
