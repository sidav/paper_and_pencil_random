package gen

import (
	"fmt"
	"strconv"
)

func (f *fibgen2) PrintInitialState() {
	for i := range f.initialState {
		f.printValueInTable(f.initialState[i])
	}
}

func (f *fibgen2) printValueInTable(value int) {
	if f.totalLinesPrinted >= f.tableRows {
		return
	}
	stringForFormat := fmt.Sprintf("%%-%dd ", len(strconv.Itoa(f.mod-1)))
	fmt.Printf(stringForFormat, value)
	f.indexInCurrentLine++
	if f.indexInCurrentLine >= f.tableColumns {
		f.indexInCurrentLine = 0
		f.totalLinesPrinted++
		fmt.Printf("\n")
	}
}

func (f *fibgen2) printIntermediateGeneratedCount() {
	f.clearCurrentLine()
	fmt.Printf("Current generated: %s", f.intToSpacedString(f.totalNumbersGenerated))
}

func (f *fibgen2) clearCurrentLine() {
	fmt.Printf("\r")
}

func (f *fibgen2) PrintResults(repeated bool) {
	fmt.Printf("===============================================\n")
	fmt.Printf("%5s %10s  %10s\n", "NUMBER", "TIMES", "PERCENTAGE")
	for i := range f.generatedNumbers {
		fmt.Printf("%6d %10d %10.2f%%\n",
			i, f.generatedNumbers[i], 100*float64(f.generatedNumbers[i])/float64(f.totalNumbersGenerated))
	}
	if repeated {
		fmt.Printf("Found period: %s\n", f.intToSpacedString(f.totalNumbersGenerated))
	} else {
		fmt.Printf("Generated until interrupt: %s\n", f.intToSpacedString(f.totalNumbersGenerated))
	}
}

func (f *fibgen2) intToSpacedString(num int) string {
	numStr := strconv.Itoa(num)
	n := len(numStr)
	if n <= 3 {
		return numStr
	}
	result := ""
	for i, digit := range numStr {
		if i > 0 && (n-i)%3 == 0 {
			result += " "
		}
		result += string(digit)
	}
	return result
}
