package main

import (
	markdowntocsv "go-mini-projects/projects/07-markdown-to-csv"
)

func main() {

	// const pathname string = "src"
	// clifilemanager.CreateNewDirectory(pathname)

	// markdowntocsv.CSVConvert()

	var filepath string = "src/sample.md"
	markdowntocsv.TableFinder(filepath)

}
