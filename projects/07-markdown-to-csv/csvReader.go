package markdowntocsv

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// TODO: create a csv reader for your buffer

func TableFinder(filepath string) {

	// reads the file as byte
	file := ReadMarkdown(filepath)

	// close the file at the end of ops
	defer file.Close()

	// converts bytes into the human readable strings
	scanner := bufio.NewScanner(file)

	// lines of table
	var tableLines []string

	// Read the file and make string ops
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// Detect table rows (lines starting and ending with '|')
		if strings.HasPrefix(line, "|") && strings.HasSuffix(line, "|") {
			tableLines = append(tableLines, line)
		}
	}

	// if the scanner gives error panic and close
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	// reads everything in tableLines
	fmt.Println("Markdown table lines loaded into buffer:")
	for _, row := range tableLines {
		fmt.Println(row)
	}

	// convert markdown values into csv values
	Convert(tableLines)

}

// Reads the file
func ReadMarkdown(filepath string) *os.File {
	// open file
	file, err := os.Open(filepath)

	if err != nil {
		panic(err)
	}
	return file
}
