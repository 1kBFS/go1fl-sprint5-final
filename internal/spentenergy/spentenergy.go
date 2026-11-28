package spentenergy

import (
	"errors"
	"math"
	"time"
)

const (
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5
)

var (
	errInvalidSteps    = errors.New("количество шагов должно быть положительным")
	errInvalidWeight   = errors.New("вес должен быть положительным")
	errInvalidHeight   = errors.New("рост должен быть положительным")
	errInvalidDuration = errors.New("продолжительность должна быть положительной")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validateParameters(steps, weight, height, duration); err != nil {
		return 0, err
	}

	return baseSpentCalories(steps, weight, height, duration) * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validateParameters(steps, weight, height, duration); err != nil {
		return 0, err
	}

	return baseSpentCalories(steps, weight, height, duration), nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	if distance <= 0 {
		return 0
	}

	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	if steps <= 0 || !isPositiveFinite(height) {
		return 0
	}

	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

func validateParameters(steps int, weight, height float64, duration time.Duration) error {
	switch {
	case steps <= 0:
		return errInvalidSteps
	case !isPositiveFinite(weight):
		return errInvalidWeight
	case !isPositiveFinite(height):
		return errInvalidHeight
	case duration <= 0:
		return errInvalidDuration
	default:
		return nil
	}
}

func baseSpentCalories(steps int, weight, height float64, duration time.Duration) float64 {
	return weight * MeanSpeed(steps, height, duration) * duration.Minutes() / minInH
}

func isPositiveFinite(value float64) bool {
	return value > 0 && !math.IsInf(value, 0)
}
