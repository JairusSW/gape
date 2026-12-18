package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

type CronSpec struct {
	Min  [60]bool
	Hour [24]bool
	DOM  [32]bool // 1..31
	Mon  [13]bool // 1..12
	DOW  [7]bool  // 0..6 (Sun=0)
}

func parseField(expr string, minV, maxV int) []bool {
	bits := make([]bool, maxV+1)
	for _, part := range strings.Split(expr, ",") {
		step := 1
		if slash := strings.IndexByte(part, '/'); slash >= 0 {
			s, err := strconv.Atoi(part[slash+1:])
			if err != nil || s <= 0 {
				panic("bad step: " + part)
			}
			step = s
			part = part[:slash]
		}
		lo, hi := minV, maxV
		if part != "*" {
			if dash := strings.IndexByte(part, '-'); dash >= 0 {
				a, err1 := strconv.Atoi(part[:dash])
				b, err2 := strconv.Atoi(part[dash+1:])
				if err1 != nil || err2 != nil || a < minV || b > maxV || a > b {
					panic("bad range: " + part)
				}
				lo, hi = a, b
			} else {
				v, err := strconv.Atoi(part)
				if err != nil || v < minV || v > maxV {
					panic("bad value: " + part)
				}
				lo = v
				if step == 1 {
					hi = v
				}
			}
		}
		for v := lo; v <= hi; v += step {
			bits[v] = true
		}
	}
	return bits
}

func ParseCron(expr string) CronSpec {
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		panic("cron must have 5 fields")
	}
	var c CronSpec
	copy(c.Min[:], parseField(fields[0], 0, 59))
	copy(c.Hour[:], parseField(fields[1], 0, 23))
	copy(c.DOM[:], parseField(fields[2], 1, 31))
	copy(c.Mon[:], parseField(fields[3], 1, 12))
	copy(c.DOW[:], parseField(fields[4], 0, 6))
	return c
}

func (c CronSpec) Next(after time.Time) time.Time {
	t := after.Truncate(time.Minute).Add(time.Minute)
	limit := t.AddDate(5, 0, 0)
	for t.Before(limit) {
		if !c.Mon[t.Month()] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !c.DOM[t.Day()] || !c.DOW[t.Weekday()] {
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
			continue
		}
		if !c.Hour[t.Hour()] {
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour()+1, 0, 0, 0, t.Location())
			continue
		}
		if !c.Min[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}
		return t
	}
	panic("no next fire time within 5 years")
}

func main() {
	// Every 15 minutes during business hours (9-17) Mon-Fri
	spec := ParseCron("*/15 9-17 * * 1-5")
	// 2025-01-03 is a Friday
	base := time.Date(2025, 1, 3, 17, 46, 0, 0, time.UTC)
	n1 := spec.Next(base)
	// Next should skip Sat Jan 4 & Sun Jan 5 -> Mon Jan 6 09:00
	want1 := time.Date(2025, 1, 6, 9, 0, 0, 0, time.UTC)
	if !n1.Equal(want1) {
		panic(fmt.Sprintf("n1 = %v, want %v", n1, want1))
	}
	n2 := spec.Next(n1)
	want2 := time.Date(2025, 1, 6, 9, 15, 0, 0, time.UTC)
	if !n2.Equal(want2) {
		panic(fmt.Sprintf("n2 = %v, want %v", n2, want2))
	}

	// Specific list: 05:30 on 1st and 15th of Feb and Aug
	spec2 := ParseCron("30 5 1,15 2,8 *")
	t := time.Date(2025, 1, 20, 0, 0, 0, 0, time.UTC)
	got := []time.Time{spec2.Next(t)}
	got = append(got, spec2.Next(got[0]))
	got = append(got, spec2.Next(got[1]))
	if got[0] != time.Date(2025, 2, 1, 5, 30, 0, 0, time.UTC) ||
		got[1] != time.Date(2025, 2, 15, 5, 30, 0, 0, time.UTC) ||
		got[2] != time.Date(2025, 8, 1, 5, 30, 0, 0, time.UTC) {
		panic(fmt.Sprintf("spec2 sequence mismatch: %v", got))
	}

	fmt.Println("OK: projects/p023_cron_scheduler")
}
