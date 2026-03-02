package main

import (
	"GoFibRandomTest/gen"
	"flag"
	"math/rand"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

var (
	seedStr              string
	maxPrintedTableLines int
	tableColumns         int

	// Gen itself
	lag1, lag2   int
	modulo       int = 10
	maxTestRolls int = 0
)

func main() {
	flag.StringVar(&seedStr, "seed", "", "Initial value (line of 0-9 digits), will be repeated if needed")
	flag.IntVar(&modulo, "mod", 10, "Modulo")
	flag.IntVar(&lag1, "l1", 10, "Lag 1")
	flag.IntVar(&lag2, "l2", 1, "Lag 2")
	flag.IntVar(&tableColumns, "cols", 0, "Print this much columns")
	flag.IntVar(&maxPrintedTableLines, "rows", 3, "Print this much lines")
	flag.Parse()

	if tableColumns == 0 {
		tableColumns = max(lag1, lag2)
	}

	if !areFlagsCorrect() {
		return
	}

	gen := gen.NewFibGen2(prepareSeed(), lag1, lag2, modulo, tableColumns, maxPrintedTableLines)
	gen.PrintInitialState()

	// "Intercept" ctrl+c and print results
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)
	go func() {
		<-c
		gen.PrintResults(false)                         // Print current results
		syscall.Kill(syscall.Getpid(), syscall.SIGTERM) // Force exit the program
	}()

	gen.GenerateUntilRepeat(true)
	gen.PrintResults(true)
}

func areFlagsCorrect() bool {
	return true
}

func prepareSeed() []int {
	seedNumbersCount := max(lag1, lag2)
	if len(seedStr) > 0 {
		return strToIntSlice(seedStr, seedNumbersCount)
	}
	var seedArray []int
	goDefaultRandom := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < seedNumbersCount; i++ {
		seedArray = append(seedArray, goDefaultRandom.Int()%modulo)
	}
	return seedArray
}

func strToIntSlice(str string, length int) []int {
	slice := make([]int, 0)
	for i := 0; i < length; i++ {
		indexInString := i % len(str)
		val, err := strconv.Atoi((str[indexInString : indexInString+1]))
		if err != nil {
			panic("Bad seed input")
		}
		slice = append(slice, val)
	}
	return slice
}
