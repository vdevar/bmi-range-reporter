package main

import (
	"errors"
	"math"
)

type Inputs struct {
	KG *float64 `json:"kg,omitempty"`
	CM *float64 `json:"cm,omitempty"`
	LB *float64 `json:"lb,omitempty"`
	IN *float64 `json:"in,omitempty"`
}

type Report struct {
	BMI      float64 `json:"bmi"`
	Category string  `json:"category"`
	System   string  `json:"system"`
	Inputs   Inputs  `json:"inputs"`
}

func ComputeMetric(kg, cm float64) (float64, error) {
	if kg <= 0 {
		return 0, errors.New("kg must be positive")
	}
	if cm <= 0 {
		return 0, errors.New("cm must be positive")
	}
	meters := cm / 100
	return kg / (meters * meters), nil
}

func ComputeImperial(lb, inches float64) (float64, error) {
	if lb <= 0 {
		return 0, errors.New("lb must be positive")
	}
	if inches <= 0 {
		return 0, errors.New("in must be positive")
	}
	kg := lb * 0.45359237
	cm := inches * 2.54
	return ComputeMetric(kg, cm)
}

func Category(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "underweight"
	case bmi < 25:
		return "normal"
	case bmi < 30:
		return "overweight"
	default:
		return "obese"
	}
}

func Round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func NewMetricReport(kg, cm float64) (Report, error) {
	raw, err := ComputeMetric(kg, cm)
	if err != nil {
		return Report{}, err
	}
	return Report{
		BMI:      Round1(raw),
		Category: Category(raw),
		System:   "metric",
		Inputs:   Inputs{KG: &kg, CM: &cm},
	}, nil
}

func NewImperialReport(lb, inches float64) (Report, error) {
	raw, err := ComputeImperial(lb, inches)
	if err != nil {
		return Report{}, err
	}
	return Report{
		BMI:      Round1(raw),
		Category: Category(raw),
		System:   "imperial",
		Inputs:   Inputs{LB: &lb, IN: &inches},
	}, nil
}
