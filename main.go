package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"Advent-Of-Code-Go/pkg/cli"
	_ "Advent-Of-Code-Go/solutions"
)

func main() {
	runCmd := flag.NewFlagSet("run", flag.ExitOnError)
	year := runCmd.Int("year", 2017, "Advent of Code year")
	day := runCmd.Int("day", 1, "Day number (1-25)")
	part := runCmd.Int("part", 1, "Part number (1 or 2)")
	inputKind := runCmd.String("input", "real", "Input selector: sample or real")
	expect := runCmd.Bool("expect", true, "Verify output against expected answer if available")

	generateCmd := flag.NewFlagSet("scaffold", flag.ExitOnError)
	genYear := generateCmd.Int("year", 2017, "Year to scaffold")
	genDay := generateCmd.Int("day", 1, "Day to scaffold")

	if len(os.Args) < 2 {
		fmt.Println("Usage: aoc <run|scaffold> [options]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "run":
		parse(runCmd)
		if err := cli.Run(*year, *day, *part, *inputKind, *expect); err != nil {
			log.Fatal(err)
		}
	case "scaffold":
		parse(generateCmd)
		if err := cli.Scaffold(*genYear, *genDay); err != nil {
			log.Fatal(err)
		}
	default:
		fmt.Println("Unknown command. Supported: run, scaffold")
		os.Exit(1)
	}
}

func parse(fs *flag.FlagSet) {
	if err := fs.Parse(os.Args[2:]); err != nil {
		log.Fatal(err)
	}
}
