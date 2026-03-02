package gen

import (
	"slices"
)

// 2 means "Adding 2 numbers"
type fibgen2 struct {
	initialState []int
	state        []int
	currentIndex int
	mod          int
	lag1, lag2   int

	// Statistics
	totalNumbersGenerated int
	generatedNumbers      []int

	// used for output
	tableColumns       int
	tableRows          int
	indexInCurrentLine int
	totalLinesPrinted  int
}

func NewFibGen2(seed []int, l1, l2, mod, tableWidth, tableHeight int) *fibgen2 {
	fg := &fibgen2{
		initialState:     append([]int(nil), seed...),
		state:            append([]int(nil), seed...),
		lag1:             min(l1, l2),
		lag2:             max(l1, l2),
		mod:              mod,
		tableColumns:     tableWidth,
		tableRows:        tableHeight,
		generatedNumbers: make([]int, mod),
	}
	return fg
}

func (f *fibgen2) GenerateUntilRepeat(verbose bool) {
	printEachGenerated := 10000
	f.next()
	for !f.isStateRepeated() {
		f.next()
		// Print "current numbers generated"
		if verbose && f.totalNumbersGenerated > 0 {
			// First 3 digits will be updated on-screen
			if f.totalNumbersGenerated/printEachGenerated > 1000 {
				printEachGenerated *= 10
			}
			if f.totalNumbersGenerated%printEachGenerated == 0 {
				f.printIntermediateGeneratedCount()
			}
		}
	}
	if verbose && f.totalNumbersGenerated > 0 {
		f.clearCurrentLine()
	}
}

func (f *fibgen2) next() {
	// Generation itself
	l1i := f.currentIndex - f.lag1
	if l1i < 0 {
		l1i += len(f.state)
	}
	l2i := f.currentIndex - f.lag2
	if l2i < 0 {
		l2i += len(f.state)
	}
	newVal := (f.state[l1i] + f.state[l2i]) % f.mod
	// Saving rolled value, increasing index
	f.state[f.currentIndex] = newVal
	f.currentIndex = (f.currentIndex + 1) % len(f.state)
	// Saving statistics
	f.totalNumbersGenerated++
	f.generatedNumbers[newVal]++
	// Print if needed
	f.printValueInTable(newVal)
}

func (f *fibgen2) isStateRepeated() bool {
	if f.totalNumbersGenerated < len(f.state) {
		return false
	}
	return slices.Equal(f.initialState, f.state)
}
