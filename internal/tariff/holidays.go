package tariff

import "time"

// NationalFixedHoliday is one fixed-date national holiday that art. 7.3
// turns into a valle day. The article counts "los días festivos de ámbito
// nacional, definidos como tales en el calendario oficial del año
// correspondiente, con exclusión tanto de los festivos sustituibles como de
// los que no tienen fecha fija", and names 6 January expressly
// (docs/tarifas.md 2).
type NationalFixedHoliday struct {
	Name  string
	Month time.Month
	Day   int
}

// nationalFixedHolidays is the table the package classifies with. Under
// D-12 only fixed-date national holidays belong here: movable ones (Easter
// Friday and friends) and transferred dates (the substitute of a holiday
// falling on a Sunday, such as 7 December 2026) are ordinary working days.
//
// Updating the table for a calendar year where the state's resolution adds
// or moves entries is a change to this slice plus its test and
// docs/tarifas.md, never a scattered if in the classifier.
var nationalFixedHolidays = []NationalFixedHoliday{
	{Name: "New Year", Month: time.January, Day: 1},
	{Name: "Epiphany", Month: time.January, Day: 6},
	{Name: "Labour Day", Month: time.May, Day: 1},
	{Name: "Assumption", Month: time.August, Day: 15},
	{Name: "National Day", Month: time.October, Day: 12},
	{Name: "All Saints", Month: time.November, Day: 1},
	{Name: "Constitution Day", Month: time.December, Day: 6},
	{Name: "Immaculate Conception", Month: time.December, Day: 8},
	{Name: "Christmas", Month: time.December, Day: 25},
}

// NationalFixedHolidays returns the fixed-date national holidays that are
// valle all day, as a copy the caller may inspect and diff against the
// official BOE calendar of the year (docs/tarifas.md 2). The nine dates are
// positions of the fixed calendar, identical for every year; the year
// parameter keeps that contract explicit instead of hiding it.
func NationalFixedHolidays(year int) []NationalFixedHoliday {
	out := make([]NationalFixedHoliday, len(nationalFixedHolidays))
	copy(out, nationalFixedHolidays)
	return out
}

// isFixedNationalHoliday reports whether the local calendar date is one of
// the nine valle holidays. 6 January is listed once: the article names it
// and the official calendar of the year holds the same date.
func isFixedNationalHoliday(month time.Month, day int) bool {
	for _, h := range nationalFixedHolidays {
		if h.Month == month && h.Day == day {
			return true
		}
	}
	return false
}
