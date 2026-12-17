
package main

import "fmt"

type SupportInput struct {
	StartHour    int             `json:"startHour"`
	EndHour      int             `json:"endHour"`
	EveryMinutes int             `json:"everyMinutes"`
	BreakMinutes int             `json:"breakMinutes"`
	Pattern      [3]int          `json:"pattern"`
	Environment  map[string]bool `json:"environment"`
}
type Pause struct {
	Time    string `json:"time"`
	Minutes int    `json:"minutes"`
	Breaths int    `json:"breaths"`
}
type Support struct {
	Pauses          []Pause  `json:"pauses"`
	PauseCount      int      `json:"pauseCount"`
	TotalPauseMin   int      `json:"totalPauseMinutes"`
	BreathsPerPause int      `json:"breathsPerPause"`
	TotalBreaths    int      `json:"totalBreaths"`
	EnvScore        int      `json:"environmentScore"`
	Tips            []string `json:"tips"`
}

func planSupport(in SupportInput) (Support, error) {
	if in.StartHour < 0 || in.EndHour > 24 || in.EndHour <= in.StartHour {
		return Support{}, fmt.Errorf("invalid hour window")
	}
	if in.EveryMinutes < 15 || in.EveryMinutes > 240 || in.BreakMinutes < 1 || in.BreakMinutes > 30 {
		return Support{}, fmt.Errorf("invalid break rhythm")
	}
	cycle := in.Pattern[0] + in.Pattern[1] + in.Pattern[2]
	if cycle < 3 || cycle > 36 {
		return Support{}, fmt.Errorf("invalid pattern")
	}
	breaths := in.BreakMinutes * 60 / cycle
	var pauses []Pause
	for t := in.StartHour*60 + in.EveryMinutes; t < in.EndHour*60; t += in.EveryMinutes {
		pauses = append(pauses, Pause{Time: fmt.Sprintf("%02d:%02d", t/60, t%60), Minutes: in.BreakMinutes, Breaths: breaths})
	}
	score, tips := 0, []string{}
	for _, k := range []string{"window", "water", "chair", "quiet"} {
		if in.Environment[k] {
			score += 25
		} else {
			tips = append(tips, "improve-"+k)
		}
	}
	if len(tips) == 0 {
		tips = append(tips, "environment-ready")
	}
	return Support{Pauses: pauses, PauseCount: len(pauses), TotalPauseMin: len(pauses) * in.BreakMinutes,
		BreathsPerPause: breaths, TotalBreaths: len(pauses) * breaths, EnvScore: score, Tips: tips}, nil
}

func demoInput() SupportInput {
	return SupportInput{StartHour: 9, EndHour: 17, EveryMinutes: 60, BreakMinutes: 3,
		Pattern: [3]int{4, 2, 6}, Environment: map[string]bool{"window": true, "water": true, "chair": true, "quiet": false}}
}
func headline(lang string) string {
	switch lang {
	case "pt":
		return "7 pausas · 21 min · 105 respirações"
	case "es":
		return "7 pausas · 21 min · 105 respiraciones"
	}
	return "7 pauses · 21 min · 105 breaths"
}
