package main

import (
	// "encoding/csv"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	csvFilename := flag.String("csv", "problems.csv", "a csv file in the format of 'question,answer'")
	timeLimit := flag.Int("timelimit", 10, "time limit for the quiz in seconds")

	flag.Parse()
	// fmt.Println(*csvFilename, *timeLimit)

	f, err := os.Open(*csvFilename)
	if err != nil {
		exit(fmt.Sprintf("Failed to open csv %s\n", *csvFilename))
	}
	csvReader := csv.NewReader(f)
	lines, err := csvReader.ReadAll()
	if err != nil {
		exit("Failed to parse provided csv file")
	}
	problems := parseLines(lines)

	counter := 0
	timer := time.NewTimer(time.Duration(*timeLimit) * time.Second)

	for i, problem := range problems {
		fmt.Printf("Problem #%d: %s\n", i+1, problem.q)
		answerCh := make(chan string)
		go func() {
			var answer string
			fmt.Scanf("%s", &answer)
			answerCh <- answer
		}()

		select {
		case <-timer.C:
			fmt.Printf("You scored %d out of %d.\n", counter, len(problems))
			return
		case answer := <-answerCh:
			if answer == problem.a {
				counter++
			}
		}

	}
	fmt.Printf("You scored %d out of %d.\n", counter, len(problems))

}

func parseLines(lines [][]string) []problem {
	ret := make([]problem, len(lines))
	for i, line := range lines {
		ret[i] = problem{
			q: line[0],
			a: strings.TrimSpace(line[1]),
		}
	}
	return ret
}

type problem struct {
	q string
	a string
}

func exit(message string) {
	fmt.Print(message)
	os.Exit(1)
}
