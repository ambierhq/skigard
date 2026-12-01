//go:build race

package scan

// raceEnabled lets timing assertions relax under the race detector, which slows
// the regular expressions down by an order of magnitude.
const raceEnabled = true
