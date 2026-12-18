package main

import "testing"

func TestDemoFootwork(t *testing.T) {
	r, err := Analyze(DemoInput()); if err != nil { t.Fatal(err) }
	if r.Metrics.M1 != "770" || r.Metrics.M2 != "6/6" || r.Metrics.M3 != "100%" { t.Fatalf("bad demo %+v", r.Metrics) }
	if len(r.Rows) != 6 || len(r.Warnings) != 0 { t.Fatalf("rows/warnings %+v", r) }
}
func TestMissingCornerWarns(t *testing.T) {
	in := Input{Drills: DemoInput().Drills[:2]}
	r, err := Analyze(in); if err != nil { t.Fatal(err) }
	if r.Metrics.M2 != "2/6" || len(r.Warnings) != 4 { t.Fatalf("%+v %v", r.Metrics, r.Warnings) }
}
func TestValidation(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil { t.Fatal("empty") }
	if _, err := Analyze(Input{Drills: []Drill{{Corner: "net", Sets: 1, Reps: 1, Seconds: 10}}}); err == nil { t.Fatal("corner") }
	if _, err := Analyze(Input{Drills: []Drill{{Corner: "front-left", Sets: 0, Reps: 1, Seconds: 10}}}); err == nil { t.Fatal("sets") }
}
func TestImbalance(t *testing.T) {
	r, _ := Analyze(Input{Drills: []Drill{{Corner: "front-left", Sets: 2, Reps: 5, Seconds: 30, Rest: 30}}})
	if r.Metrics.M3 != "0%" { t.Fatalf("balance %s", r.Metrics.M3) }
}
