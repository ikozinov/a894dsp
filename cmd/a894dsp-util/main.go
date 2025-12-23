package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"a894dsp/pkg/a894dsp"
	"a894dsp/pkg/cmdline"
	"a894dsp/pkg/rew"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	switch os.Args[1] {
	case "show":
		if len(os.Args) != 3 {
			printUsage()
			return
		}
		showSettings(os.Args[2])
	case "create":
		if len(os.Args) != 3 {
			printUsage()
			return
		}
		createDefaultFile(os.Args[2])
	case "replace":
		if len(os.Args) != 5 {
			printUsage()
			return
		}
		replaceEQ(os.Args[2], os.Args[3], os.Args[4])
	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage: a894dsp-util <command> [arguments]")
	fmt.Println("Commands:")
	fmt.Println("  show <file.clh>              Show settings from a .clh file")
	fmt.Println("  create <file.clh>            Create a new .clh file with default settings")
	fmt.Println("  replace <in.clh> <rew.txt> <out.clh>  Replace EQ settings from a REW file")
}

func showSettings(filePath string) {
	log.Println("Starting deserialization...")

	// 1. Read the .clh file
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Failed to read file %s: %v", filePath, err)
	}

	// 2. Extract hex data
	contentStr := string(fileContent)
	contentStr = strings.TrimSpace(contentStr)
	if !strings.HasPrefix(contentStr, a894dsp.DeviceFlag+"##") {
		log.Fatalf("Invalid file format: missing device flag prefix")
	}
	hexData := contentStr[len(a894dsp.DeviceFlag)+2:]

	// 3. Deserialize the data
	data, err := a894dsp.Deserialize(hexData)
	if err != nil {
		log.Fatalf("Failed to deserialize data: %v", err)
	}

	// 4. Print all settings
	fmt.Printf("Successfully deserialized data from %s\n", filePath)

	cmdline.ShowSettings(data)
}

func createDefaultFile(filePath string) {
	log.Printf("Creating default file: %s\n", filePath)
	data := a894dsp.NewDataAll()
	hexData := a894dsp.SaveToPhone(data)
	err := os.WriteFile(filePath, []byte(hexData), 0644)
	if err != nil {
		log.Fatalf("Failed to write to file %s: %v", filePath, err)
	}
	log.Printf("Successfully created %s\n", filePath)
}

func replaceEQ(inClh, rewFile, outClh string) {
	log.Printf("Replacing EQ in %s with data from %s, saving to %s\n", inClh, rewFile, outClh)

	// 1. Read and deserialize the input .clh file
	fileContent, err := os.ReadFile(inClh)
	if err != nil {
		log.Fatalf("Failed to read file %s: %v", inClh, err)
	}
	contentStr := string(fileContent)
	contentStr = strings.TrimSpace(contentStr)
	if !strings.HasPrefix(contentStr, a894dsp.DeviceFlag+"##") {
		log.Fatalf("Invalid file format: missing device flag prefix")
	}
	hexData := contentStr[len(a894dsp.DeviceFlag)+2:]
	data, err := a894dsp.Deserialize(hexData)
	if err != nil {
		log.Fatalf("Failed to deserialize data: %v", err)
	}

	// 2. Parse the REW file
	rewSettings, err := rew.ParseRewFile(rewFile)
	if err != nil {
		log.Fatalf("Failed to parse REW file: %v", err)
	}

	// 3. Update the DataAll struct with REW settings
	defaultData := a894dsp.NewDataAll()
	for ch, settings := range rewSettings {
		chIdx := ch - 1
		if chIdx >= 0 && chIdx < a894dsp.OutputSoundNum {
			log.Printf("Updating Channel %d\n", ch)
			// Reset all EQ bands for the channel to default
			data.OData[chIdx].Eq = defaultData.OData[chIdx].Eq

			for i, setting := range settings {
				if i < a894dsp.OutputSegNum {
					data.OData[chIdx].Eq[i].F.Val = int16(setting.Freq)
					data.OData[chIdx].Eq[i].G.Val = float32(setting.Gain)
					data.OData[chIdx].Eq[i].Q.Val = float32(setting.Q)
				}
			}
		}
	}

	// 4. Serialize and save to the output .clh file
	newHexData := a894dsp.SaveToPhone(data)
	err = os.WriteFile(outClh, []byte(newHexData), 0644)
	if err != nil {
		log.Fatalf("Failed to write to file %s: %v", outClh, err)
	}

	log.Printf("Successfully created %s\n", outClh)
}
