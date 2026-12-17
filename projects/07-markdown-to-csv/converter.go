package markdowntocsv

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func CSVConvert() {

	// TODO: read sample markdown table  into buffer
	// read a file into buffer

	var markdown string = `
	| Name  | Age | City     |
|-------|-----|----------|
| Alice |  30 | New York |
| Bob   |  25 | London   |
| Carol |  27 | Paris    |
	`

	// lines
	lines := strings.Split(strings.TrimSpace(markdown), "\n")

	// create a hashmap for records
	var records [][]string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// skip the seperator lines
		if strings.Contains(line, "---") {
			continue
		}

		// trim the markdown table border
		cells := strings.Split(strings.Trim(line, "|"), "|")

		for i := range cells {

			// clean every value via trimming
			cells[i] = strings.TrimSpace(cells[i])
		}

		// add records into hashmap
		records = append(records, cells)
	}

	// create output.csv to write cleaned values
	file, err := os.Create("output.csv")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	// write values into a csv writer
	writer := csv.NewWriter(file)
	defer writer.Flush() // flush csv writer at the end of operation from your buffer memory

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			panic(err)
		}
	}

	fmt.Println("Markdown table is ready")

}

func Convert(tablelines []string) {

	var records [][]string

	for _, row := range tablelines {
		// skip separator row
		if strings.Contains(row, "---") {
			continue
		}
		cells := strings.Split(strings.Trim(row, "|"), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(cells[i])
		}
		records = append(records, cells)
	}

	// Write to CSV
	out, err := os.Create("output.csv")
	if err != nil {
		panic(err)
	}
	defer out.Close()

	writer := csv.NewWriter(out)
	defer writer.Flush()

	for _, record := range records {
		if err := writer.Write(record); err != nil {
			panic(err)
		}
	}

	fmt.Println("Markdown table converted to output.csv")
}
