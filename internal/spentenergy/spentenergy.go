package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы.
const (
	mInKm                      = 1000
	minInH                     = 60
	stepLengthCoefficient      = 0.45
	walkingCaloriesCoefficient = 0.5 // корректирующий коэффициент для ходьбы
)

func Distance(steps int, height float64) float64 {
	return float64(steps) * (height * stepLengthCoefficient) / mInKm
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// 1. Проверка параметров
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные входные параметры")
	}

	// 2. Расчет средней скорости
	meanSpeed := MeanSpeed(steps, height, duration)

	// 3. Расчет калорий по инструкции: (weight * meanSpeed * durationInMinutes) / minInH
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// 1. Проверка параметров
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("некорректные входные параметры")
	}

	// 2. Расчет средней скорости
	meanSpeed := MeanSpeed(steps, height, duration)

	// 3. Расчет калорий по инструкции:
	// (weight * meanSpeed * durationInMinutes) / minInH * walkingCaloriesCoefficient
	durationInMinutes := duration.Minutes()
	calories := (weight * meanSpeed * durationInMinutes) / minInH * walkingCaloriesCoefficient

	return calories, nil
}
