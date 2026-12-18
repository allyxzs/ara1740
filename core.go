package main

import ("encoding/json"; "fmt"; "math"; "strings")

const Agent = "ara1740"
const Port = 17400
const Version = "1.0.0"

type Metrics struct { M1 string `json:"m1"`; M2 string `json:"m2"`; M3 string `json:"m3"` }
type Row struct { Label string `json:"label"`; Value float64 `json:"value"`; Note string `json:"note"` }
type Result struct {
	Agent string `json:"agent"`; Headline string `json:"headline"`
	Metrics Metrics `json:"metrics"`; Rows []Row `json:"rows"`; Warnings []string `json:"warnings"`
}
const demoJSON = `{
 "drills": [
  {
   "corner": "front-left",
   "sets": 4,
   "reps": 12,
   "seconds": 30,
   "rest": 20
  },
  {
   "corner": "front-right",
   "sets": 4,
   "reps": 12,
   "seconds": 30,
   "rest": 20
  },
  {
   "corner": "mid-left",
   "sets": 3,
   "reps": 14,
   "seconds": 35,
   "rest": 25
  },
  {
   "corner": "mid-right",
   "sets": 3,
   "reps": 14,
   "seconds": 35,
   "rest": 25
  },
  {
   "corner": "back-left",
   "sets": 4,
   "reps": 10,
   "seconds": 40,
   "rest": 30
  },
  {
   "corner": "back-right",
   "sets": 4,
   "reps": 10,
   "seconds": 40,
   "rest": 30
  }
 ]
}`

type Drill struct {
	Corner string `json:"corner"`; Sets int `json:"sets"`; Reps int `json:"reps"`
	Seconds int `json:"seconds"`; Rest int `json:"rest"`
}
type Input struct { Drills []Drill `json:"drills"` }
var corners = []string{"front-left","front-right","mid-left","mid-right","back-left","back-right"}
func Analyze(in Input) (Result, error) {
	if len(in.Drills) == 0 { return Result{}, fmt.Errorf("no drills given") }
	valid := map[string]bool{}; for _, c := range corners { valid[c] = true }
	work, rest, left, right := 0, 0, 0, 0
	seen := map[string]int{}; load := map[string]int{}
	for _, d := range in.Drills {
		if !valid[d.Corner] { return Result{}, fmt.Errorf("unknown corner %q (use the six court corners)", d.Corner) }
		if d.Sets <= 0 || d.Reps <= 0 || d.Seconds <= 0 || d.Rest < 0 { return Result{}, fmt.Errorf("sets/reps/seconds must be positive for %s", d.Corner) }
		w := d.Sets * d.Seconds; work += w; rest += d.Sets * d.Rest
		seen[d.Corner]++; load[d.Corner] += d.Sets * d.Reps
		if strings.HasSuffix(d.Corner, "left") { left += w } else { right += w }
	}
	rows := []Row{}; warn := []string{}
	for _, c := range corners {
		rows = append(rows, Row{Label: c, Value: float64(load[c]), Note: fmt.Sprintf("%d drill block(s)", seen[c])})
		if seen[c] == 0 { warn = append(warn, "Corner never trained: "+c) }
	}
	balance := 100.0
	if left+right > 0 { balance = 100 * (1 - math.Abs(float64(left-right))/float64(left+right)) }
	if rest > 0 && float64(work)/float64(rest) > 2 { warn = append(warn, "Work:rest above 2:1 — footwork quality usually drops; add rest.") }
	if work > 3600 { warn = append(warn, "Over 60 minutes of footwork work: split the session or cut sets.") }
	return Result{Agent: Agent, Headline: fmt.Sprintf("%d s of corner work, %d s rest, %d/6 corners covered.", work, rest, len(seen)),
		Metrics: Metrics{M1: fmt.Sprint(work), M2: fmt.Sprintf("%d/6", len(seen)), M3: fmt.Sprintf("%.0f%%", balance)},
		Rows: rows, Warnings: warn}, nil
}
func DemoInput() Input { var in Input; _ = json.Unmarshal([]byte(demoJSON), &in); return in }
