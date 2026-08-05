package main

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func almostEqual(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}

func TestComputeMetric(t *testing.T) {
	tests := []struct {
		name string
		kg   float64
		cm   float64
		want float64
		bad  bool
	}{
		{"normal range", 70, 175, 22.857, false},
		{"underweight", 50, 170, 17.301, false},
		{"zero height", 70, 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComputeMetric(tt.kg, tt.cm)
			if tt.bad {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !almostEqual(got, tt.want, 0.001) {
				t.Fatalf("BMI = %.3f, want %.3f", got, tt.want)
			}
		})
	}
}

func TestComputeImperial(t *testing.T) {
	got, err := ComputeImperial(154.3, 68.9)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !almostEqual(got, 22.85, 0.05) {
		t.Fatalf("BMI = %.2f, want about 22.85", got)
	}
}

func TestCategory(t *testing.T) {
	tests := []struct {
		bmi  float64
		want string
	}{
		{18.4, "underweight"},
		{18.5, "normal"},
		{24.9, "normal"},
		{25, "overweight"},
		{29.9, "overweight"},
		{30, "obese"},
	}
	for _, tt := range tests {
		if got := Category(tt.bmi); got != tt.want {
			t.Fatalf("Category(%.1f) = %q, want %q", tt.bmi, got, tt.want)
		}
	}
}

func TestNewMetricReport(t *testing.T) {
	report, err := NewMetricReport(70, 175)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if report.BMI != 22.9 {
		t.Fatalf("BMI = %.1f, want 22.9", report.BMI)
	}
	if report.Category != "normal" {
		t.Fatalf("category = %q, want normal", report.Category)
	}
	if report.System != "metric" {
		t.Fatalf("system = %q, want metric", report.System)
	}
	if report.Inputs.KG == nil || *report.Inputs.KG != 70 {
		t.Fatalf("kg input was not preserved")
	}
	if report.Inputs.CM == nil || *report.Inputs.CM != 175 {
		t.Fatalf("cm input was not preserved")
	}
}

func TestValidation(t *testing.T) {
	if _, err := NewMetricReport(0, 175); err == nil {
		t.Fatal("expected metric weight error")
	}
	if _, err := NewImperialReport(154.3, 0); err == nil {
		t.Fatal("expected imperial height error")
	}
}

func TestRunText(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--kg", "70", "--cm", "175"}, &out)
	if code != 0 {
		t.Fatalf("run returned %d: %s", code, out.String())
	}
	if !strings.Contains(out.String(), "BMI: 22.9 (normal)") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestRunJSON(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--lb", "154.3", "--in", "68.9", "--json"}, &out)
	if code != 0 {
		t.Fatalf("run returned %d: %s", code, out.String())
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if report.System != "imperial" {
		t.Fatalf("system = %q, want imperial", report.System)
	}
	if report.Category != "normal" {
		t.Fatalf("category = %q, want normal", report.Category)
	}
	if report.Inputs.LB == nil || *report.Inputs.LB != 154.3 {
		t.Fatalf("lb input was not preserved")
	}
}

func TestRunRejectsMixed(t *testing.T) {
	var out bytes.Buffer
	code := run([]string{"--kg", "70", "--lb", "154"}, &out)
	if code != 2 {
		t.Fatalf("run returned %d, want 2", code)
	}
	if !strings.Contains(out.String(), "not both") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}
