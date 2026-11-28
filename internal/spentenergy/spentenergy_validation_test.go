package spentenergy

import (
	"math"
	"testing"
	"time"
)

func TestDistanceRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		steps  int
		height float64
	}{
		{name: "отрицательные шаги", steps: -100, height: 1.75},
		{name: "нулевой рост", steps: 1000, height: 0},
		{name: "NaN вместо роста", steps: 1000, height: math.NaN()},
		{name: "бесконечный рост", steps: 1000, height: math.Inf(1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Distance(tt.steps, tt.height); got != 0 {
				t.Fatalf("Distance(%d, %v) = %v, ожидалось 0", tt.steps, tt.height, got)
			}
		})
	}
}

func TestMeanSpeedRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		steps    int
		height   float64
		duration time.Duration
	}{
		{name: "отрицательные шаги", steps: -1000, height: 1.75, duration: time.Hour},
		{name: "нулевой рост", steps: 1000, height: 0, duration: time.Hour},
		{name: "NaN вместо роста", steps: 1000, height: math.NaN(), duration: time.Hour},
		{name: "бесконечный рост", steps: 1000, height: math.Inf(1), duration: time.Hour},
		{name: "нулевая продолжительность", steps: 1000, height: 1.75, duration: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MeanSpeed(tt.steps, tt.height, tt.duration); got != 0 {
				t.Fatalf("MeanSpeed(%d, %v, %v) = %v, ожидалось 0", tt.steps, tt.height, tt.duration, got)
			}
		})
	}
}

func TestSpentCaloriesRejectNonFiniteValues(t *testing.T) {
	tests := []struct {
		name              string
		weight            float64
		height            float64
		calculateCalories func(int, float64, float64, time.Duration) (float64, error)
	}{
		{name: "бег, NaN вместо веса", weight: math.NaN(), height: 1.75, calculateCalories: RunningSpentCalories},
		{name: "бег, бесконечный вес", weight: math.Inf(1), height: 1.75, calculateCalories: RunningSpentCalories},
		{name: "бег, NaN вместо роста", weight: 75, height: math.NaN(), calculateCalories: RunningSpentCalories},
		{name: "ходьба, бесконечный рост", weight: 75, height: math.Inf(1), calculateCalories: WalkingSpentCalories},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calories, err := tt.calculateCalories(1000, tt.weight, tt.height, time.Hour)
			if err == nil {
				t.Fatal("ожидалась ошибка, получен nil")
			}
			if calories != 0 {
				t.Fatalf("калории = %v, ожидалось 0", calories)
			}
		})
	}
}
