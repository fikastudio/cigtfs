package main

import "time"

func Timetables() []Timetable {

	var tts []Timetable
	{
		t := Timetable{
			RouteID:   GYSA,
			StartDate: time.Date(2024, time.July, 15, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 15, 23, 59, 59, 0, london),
			Exceptions: []time.Time{
				time.Date(2024, time.July, 20, 0, 0, 0, 0, london),
			},
		}

		t.Add(Service{Time: "08:30", Monday: true, Tuesday: true, Wednesday: true, Thursday: true, Friday: true, Saturday: true})
		t.AddDaily("10:15")
		t.AddDaily("12:00")
		t.AddDaily("15:30")
		t.AddDaily("17:10")
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   SAGY,
			StartDate: time.Date(2024, time.July, 15, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 15, 23, 59, 59, 0, london),
			Exceptions: []time.Time{
				time.Date(2024, time.July, 20, 0, 0, 0, 0, london),
			},
		}

		t.Add(Service{Time: "09:20", Monday: true, Tuesday: true, Wednesday: true, Thursday: true, Friday: true, Saturday: true})
		t.AddDaily("11:10")
		t.AddDaily("14:45")
		t.AddDaily("16:20")
		t.AddDaily("18:00")
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   GYSA,
			StartDate: time.Date(2024, time.July, 20, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 20, 23, 59, 59, 0, london),
		}

		t.AddDaily("08:00")
		t.AddDaily("08:05")
		t.AddDaily("09:45")
		t.AddDaily("10:00")
		t.AddDaily("11:30")
		t.AddDaily("11:45")
		t.AddDaily("15:30")
		t.AddDaily("17:10")
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   SAGY,
			StartDate: time.Date(2024, time.July, 20, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 20, 23, 59, 59, 0, london),
		}

		t.AddDaily("08:50")
		t.AddDaily("10:30")
		t.AddDaily("16:00")
		t.AddDaily("16:30")
		t.AddDaily("18:00")
		t.AddDaily("18:10")
		t.AddDaily("19:40")
		t.AddDaily("20:00")
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   SAGY,
			StartDate: time.Date(2024, time.August, 23, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.August, 23, 23, 59, 59, 0, london),
		}

		t.AddDaily("20:30")
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   GYSA,
			StartDate: time.Date(2024, time.September, 9, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 29, 23, 59, 59, 0, london),
		}

		t.Add(Service{Time: "08:30", Monday: true, Wednesday: true, Friday: true, Saturday: true})
		t.AddDaily("10:15")
		t.Add(Service{Time: "16:00", Monday: true, Tuesday: true, Wednesday: true, Thursday: true, Sunday: true})
		t.Add(Service{Time: "15:30", Friday: true, Saturday: true})
		t.Add(Service{Time: "17:10", Friday: true, Saturday: true})
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   SAGY,
			StartDate: time.Date(2024, time.September, 9, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 29, 23, 59, 59, 0, london),
		}

		t.Add(Service{Time: "09:20", Monday: true, Wednesday: true, Friday: true, Saturday: true})
		t.AddDaily("11:10")
		t.Add(Service{Time: "17:00", Monday: true, Tuesday: true, Wednesday: true, Thursday: true, Sunday: true})
		t.Add(Service{Time: "16:20", Friday: true, Saturday: true})
		t.Add(Service{Time: "18:00", Friday: true, Saturday: true})
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   GYSA,
			StartDate: time.Date(2024, time.September, 26, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 26, 23, 59, 59, 0, london),
		}

		t.AddDaily("12:00")
		tts = append(tts, t)
	}

	{
		t := Timetable{
			RouteID:   SAGY,
			StartDate: time.Date(2024, time.September, 26, 0, 0, 0, 0, london),
			EndDate:   time.Date(2024, time.September, 26, 23, 59, 59, 0, london),
		}

		t.AddDaily("12:45")
		tts = append(tts, t)
	}

	return tts
}
