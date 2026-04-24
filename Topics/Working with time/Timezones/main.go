package main

import (
    "fmt"
    "time"
)

const (
	Year  = 1902
	Month = 11
	Day   = 2
)

// DO NOT delete the comments on each line below!
func main() {
    utc := time.Date(Year, Month, Day, 0, 0, 0, 0, time.UTC)
    london := utc.Add(1 * time.Hour) // nolint: gomnd
    moscow := utc.Add(? * time.Hour) // nolint: gomnd
    newYork := utc.Add(-4 * ?) // nolint: gomnd
    hongKong := utc.Add(?) // nolint: gomnd
    tokyo := utc.Add(?) // nolint: gomnd
    darwin := utc.Add(? + ?*time.Minute) // nolint: gomnd

    fmt.Printf("London: %v\n", London)
    //Repeat for:
    //Moscow
    //New York
    //Hong Kong
    //Tokyo
    //Darwin
}