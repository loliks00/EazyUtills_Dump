package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
)

const (
	SettingsModeLetters = iota
	SettingsModeHex
	SettingsModeAdvHex
	SettingsModeWasm
)

var Settings = struct {
	Mode    int
	File    string
	ModeSet bool
}{
	Mode:    SettingsModeLetters,
	File:    "",
	ModeSet: false,
}

func ParsePath(currentpath string, filename string) string {
	for {
		path := filename[0:2]
		if path == ".." {
			filename = filename[3:]
			for i := len(currentpath) - 1; i >= 0; i-- {
				if currentpath[i] == os.PathSeparator {
					currentpath = currentpath[0:i]
					break
				}
			}
			continue
		} else {
			return currentpath + string(os.PathSeparator) + filename
		}
	}
}

func PrintHex(file []byte) {
	for i := 1; i < len(file); i += 1 {
		fmt.Printf("%02x", file[i])
		if i%16 == 0 {
			fmt.Printf("\n")
			continue
		}
		if i%4 == 0 {
			fmt.Printf(" ")
			continue
		}
	}
}

func PrintLet(file []byte) {
	fmt.Println(string(file))
}

func PrintAdvHex(file []byte) {
	const bytesPerLine = 16

	for offset := 0; offset < len(file); offset += bytesPerLine {
		fmt.Printf("%08x  ", offset)

		line := file[offset:]
		if len(line) > bytesPerLine {
			line = line[:bytesPerLine]
		}
		for i := 0; i < bytesPerLine; i++ {
			if i < len(line) {
				fmt.Printf("%02x ", line[i])
			} else {
				fmt.Print("   ")
			}
			if i == 7 {
				fmt.Print(" ")
			}
		}

		fmt.Print(" |")
		for i := 0; i < len(line); i++ {
			b := line[i]
			if b >= 32 && b <= 126 {
				fmt.Printf("%c", b)
			} else {
				fmt.Print(".")
			}
		}
		for i := len(line); i < bytesPerLine; i++ {
			fmt.Print(" ")
		}

		fmt.Println("|")
	}
	fmt.Printf("%08x\n", len(file))
}

func ParseArgs(arg string) {
	switch arg {
	case "-let":
		if Settings.ModeSet {
			fmt.Print("Error: Mode is Already set")
			os.Exit(1)
		}
		Settings.ModeSet = true
		Settings.Mode = SettingsModeLetters
	case "-hex":
		if Settings.ModeSet {
			fmt.Print("Error: Mode is Already set")
			os.Exit(1)
		}
		Settings.ModeSet = true
		Settings.Mode = SettingsModeHex
	case "-advhex":
		if Settings.ModeSet {
			fmt.Print("Error: Mode is Already set")
			os.Exit(1)
		}
		Settings.ModeSet = true
		Settings.Mode = SettingsModeAdvHex
	case "-help":
		fmt.Println("Usage: dump [options] filename")
		fmt.Println("Options:")
		fmt.Println("  -let      Print file (Default)")
		fmt.Println("  -hex      Print file in hexadecimal format")
		fmt.Println("  -advhex   Print file in hexadecimal format with additional information")
		fmt.Println("  -help     Show this help message")
		fmt.Println("  -version  Show Dump version")
		fmt.Println("  -location Show Dump executable path")
		os.Exit(0)
	case "-version":
		fmt.Println("Dump version 1.0.0")
		os.Exit(0)
	case "-location":
		fmt.Println("Dump exe location:", os.Args[0])
		os.Exit(0)
	default:
		fmt.Println("Error: unknown flag", arg)
		os.Exit(1)
	}
}

func main() {
	isFlag := regexp.MustCompile(`^-`)
	currentpath, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	for i := range os.Args[1:] {
		if isFlag.MatchString(os.Args[i+1]) {
			ParseArgs(os.Args[i+1])
		} else {
			if Settings.File != "" {
				fmt.Println("Error: to many files specified")
				os.Exit(1)
			}
			Settings.File = os.Args[i+1]
		}
	}
	if Settings.File == "" {
		fmt.Println("Error: No file selected")
		os.Exit(1)
	}
	file, err := os.ReadFile(ParsePath(currentpath, Settings.File))
	if err != nil {
		log.Fatal(err)
	}
	switch Settings.Mode {
	case SettingsModeLetters:
		PrintLet(file)
	case SettingsModeHex:
		PrintHex(file)
	case SettingsModeAdvHex:
		PrintAdvHex(file)
	default:
		fmt.Println("DEBUG: UNKNOWN SETTINGSMODE flag not implemented")
	}

}
