package main

import (
	clifilemanager "go-mini-projects/projects/04-cli-file-manager"
)

func main() {

	const pathname string = "src"

	clifilemanager.CreateNewDirectory(pathname)
}
