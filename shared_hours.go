package main

import (
	"fmt"
	"time"
	_ "time/tzdata"
)

type Team struct {
	Zone  string `json:"zone"`
	Start int    `json:"start"`
	End   int    `json:"end"`
}

type Input struct {
	Date  string `json:"date"`
	Teams []Team `json:"teams"`
}

// SharedHours finds shared working hours for a Bangkok team and colleagues abroad.
func SharedHours(in Input) ([]string, error) {
	var zero []string
	day, err := time.Parse(time.DateOnly, in.Date)
	if err != nil || len(in.Teams) == 0 {
		return zero, fmt.Errorf("check date and team list")
	}
	zones := make([]*time.Location, len(in.Teams))
	for i, t := range in.Teams {
		if t.Zone == "" || t.Zone == "Local" || t.Start < 0 || t.End > 24 || t.Start >= t.End {
			return zero, fmt.Errorf("check zone and working hours")
		}
		zones[i], err = time.LoadLocation(t.Zone)
		if err != nil {
			return nil, err
		}
	}
	out := []string{}
	for h := 0; h < 24; h++ {
		instant := day.Add(time.Duration(h) * time.Hour)
		all := true
		for i, t := range in.Teams {
			local := instant.In(zones[i]).Hour()
			if local < t.Start || local >= t.End {
				all = false
				break
			}
		}
		if all {
			out = append(out, instant.Format("15:04Z"))
		}
	}
	return out, nil
}
