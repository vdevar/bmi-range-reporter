package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func run(args []string, stdout io.Writer) int {
	fs := flag.NewFlagSet("bmi", flag.ContinueOnError)
	fs.SetOutput(stdout)
	kg := fs.Float64("kg", 0, "weight in kilograms")
	cm := fs.Float64("cm", 0, "height in centimeters")
	lb := fs.Float64("lb", 0, "weight in pounds")
	inches := fs.Float64("in", 0, "height in inches")
	jsonOut := fs.Bool("json", false, "print JSON report")
	fs.Usage = func() {
		fmt.Fprintln(stdout, "usage: bmi (--kg N --cm N | --lb N --in N) [--json]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	metric := *kg != 0 || *cm != 0
	imperial := *lb != 0 || *inches != 0
	if metric && imperial {
		fmt.Fprintln(stdout, "error: choose metric or imperial flags, not both")
		return 2
	}
	if !metric && !imperial {
		fs.Usage()
		return 2
	}
	var report Report
	var err error
	if metric {
		if *kg <= 0 || *cm <= 0 {
			fmt.Fprintln(stdout, "error: --kg and --cm must both be positive")
			return 2
		}
		report, err = NewMetricReport(*kg, *cm)
	} else {
		if *lb <= 0 || *inches <= 0 {
			fmt.Fprintln(stdout, "error: --lb and --in must both be positive")
			return 2
		}
		report, err = NewImperialReport(*lb, *inches)
	}
	if err != nil {
		fmt.Fprintf(stdout, "error: %v\n", err)
		return 2
	}
	if *jsonOut {
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(report); err != nil {
			fmt.Fprintf(stdout, "error: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(stdout, "BMI: %.1f (%s)\n", report.BMI, report.Category)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout))
}
