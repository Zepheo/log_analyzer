package main

import (
	"bufio"
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Session struct {
	StartLine  int
	EndLine    int
	UsageStats map[string]map[string]int
}

func main() {
	filePtr := flag.String("f", "", "Path to log file to analyze (Required)")
	output := flag.String("o", "", "File to save output, if not set will only print to terminal")

	flag.Parse()

	if *filePtr == "" {
		fmt.Println("Error: The -file flag is required.")
		flag.Usage()
		os.Exit(1)
	}

	fmt.Printf("=== Analyzing ===\n=== %s ===\n", *filePtr)

	file, err := os.Open(*filePtr)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer file.Close()

	var allSessions []Session
	var currentSession *Session

	lineCount := 0
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lineCount++
		line := scanner.Text()

		isZoneInfo := strings.Contains(line, "ZONE_INFO")
		isMoltenCore := strings.Contains(strings.ToLower(line), "molten core")

		// 1. STARTING/CONTINUING A SESSION
		if isZoneInfo && isMoltenCore {
			if currentSession == nil {
				// New session starts
				currentSession = &Session{
					StartLine:  lineCount,
					UsageStats: make(map[string]map[string]int),
				}
			}
			continue
		}

		// 2. EXITING A SESSION
		if isZoneInfo && !isMoltenCore && currentSession != nil {
			currentSession.EndLine = lineCount
			allSessions = append(allSessions, *currentSession)
			currentSession = nil
			continue
		}

		// 3. COLLECTING DATA BETWEEN BOUNDARIES
		if currentSession != nil && strings.Contains(line, " uses ") {
			parseLine(line, currentSession.UsageStats)
		}
	}

	if currentSession != nil {
		currentSession.EndLine = lineCount
		allSessions = append(allSessions, *currentSession)
	}

	if output != nil {
		saveToCSV(*output, allSessions)
	} else {
		displayResults(allSessions)
	}
}

func parseLine(line string, stats map[string]map[string]int) {
	// Example: "2/8 20:22:33.561 Marsch uses Rumsey Rum Black Label."

	// Split by " uses " to separate (Timestamp + Player) from (Item + Target)
	parts := strings.Split(line, " uses ")
	if len(parts) < 2 {
		return
	}

	// Get Player Name (Last word before "uses")
	leftSide := strings.Fields(parts[0])
	playerName := leftSide[len(leftSide)-1]

	// Get Item Name (Everything after "uses", removing trailing period)
	rightSide := strings.TrimSuffix(parts[1], ".")

	// Handle the "on [Target]" case
	if strings.Contains(rightSide, " on ") {
		itemParts := strings.Split(rightSide, " on ")
		rightSide = itemParts[0]
	}
	itemName := strings.TrimSpace(rightSide)

	// Update the nested map
	if stats[playerName] == nil {
		stats[playerName] = make(map[string]int)
	}
	stats[playerName][itemName]++
}

func displayResults(sessions []Session) {
	for i, s := range sessions {
		fmt.Printf("--- Molten Core Session %d (Lines %d-%d) ---\n", i+1, s.StartLine, s.EndLine)
		for player, items := range s.UsageStats {
			fmt.Printf("  Player: %s\n", player)
			for item, count := range items {
				fmt.Printf("    - %-25s x%d\n", item, count)
			}
		}
		fmt.Println()
	}
}
func saveToCSV(filename string, sessions []Session) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Error creating CSV:", err)
		return
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write Header
	writer.Write([]string{"Player", "Item", "Count"})

	for _, s := range sessions {
		for player, items := range s.UsageStats {
			for item, count := range items {
				row := []string{
					player,
					item,
					strconv.Itoa(count),
				}
				writer.Write(row)
			}
		}
	}
	fmt.Printf("Success! Data saved to %s\n", filename)
}
