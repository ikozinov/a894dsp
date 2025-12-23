package rew

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type RewEqSettings struct {
	Freq float64
	Gain float64
	Q    float64
}

func ParseRewFile(filePath string) (map[int][]RewEqSettings, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open REW file: %w", err)
	}
	defer file.Close()

	rewSettings := make(map[int][]RewEqSettings)
	var currentChannel int = -1

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "## CH") {
			chStr := strings.TrimPrefix(line, "## CH")
			ch, err := strconv.Atoi(chStr)
			if err != nil {
				return nil, fmt.Errorf("failed to parse channel number from line: %s", line)
			}
			currentChannel = ch
			rewSettings[currentChannel] = make([]RewEqSettings, 0)
			// Skip next 2 lines (header)
			scanner.Scan()
			scanner.Scan()
		} else if currentChannel != -1 && len(line) > 0 && strings.Contains(line, "PK") { // Process only PEQ lines
			fields := strings.Fields(line)
			if len(fields) < 7 {
				continue // or log a warning
			}

			freq, err := strconv.ParseFloat(fields[4], 64)
			if err != nil {
				return nil, fmt.Errorf("failed to parse frequency from line: %s", line)
			}

			gain, err := strconv.ParseFloat(fields[5], 64)
			if err != nil {
				return nil, fmt.Errorf("failed to parse gain from line: %s", line)
			}

			q, err := strconv.ParseFloat(fields[6], 64)
			if err != nil {
				return nil, fmt.Errorf("failed to parse Q from line: %s", line)
			}

			rewSettings[currentChannel] = append(rewSettings[currentChannel], RewEqSettings{
				Freq: freq,
				Gain: gain,
				Q:    q,
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading REW file: %w", err)
	}

	return rewSettings, nil
}
