package clifilemanager

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// path existence checker
func PathExists(path string) bool {
	_, err := os.Stat(path)
	if err != nil {
		return false
	}
	return true
}

// list files in directory
// PASSED: passed works with absolute path
func ListFiles(dir string) error {

	if PathExists(dir) == false {
		fmt.Printf("There is no Path: %s\n", dir)
	} else {
		fmt.Printf("Path Exists: %s\n", dir)
	}

	files, err := os.ReadDir(dir) // ReadDir reads the named directory, returning all its directory entries sorted by filename.

	if err != nil {
		return fmt.Errorf("Failed to read directory: %q: %w", dir, err)
	}

	fmt.Println(strings.Repeat("=", 50))
	fmt.Println("Files In Directory")
	fmt.Println(strings.Repeat("=", 50))

	for indexVal, fileName := range files {
		fmt.Printf("%d - %s\n", indexVal, fileName.Name())
	}

	fmt.Println(strings.Repeat("=", 50))

	return nil
}

// Create new Directory
func CreateNewDirectory(dir string) error {

	// TODO: file mode 0755 and other file modes rwx+
	// err := os.Mkdir(dir, 0755)
	err := os.MkdirAll(dir, 0755)

	if err != nil {
		return err
	}

	fmt.Println("Directory created:", dir)
	return nil
}

// TODO: Create new File
func CreateNewFile(filename string) error {
	return nil
}

// TODO: file finder
func FindFile(filename string) error {

	return nil
}

// TODO: rename file function
func RenameFile(filename string) error {

	return nil
}

// file remove
func RemoveFile(filename string) error {
	err := os.Remove(filename)

	if err != nil {
		return err
	}

	fmt.Println("File Deleted:", filename)
	return nil
}

// file move
// TODO: move file function

// file copy
func CopyFile(src, dest string) error {
	sourceFile, err := os.Open(src)

	if err != nil {
		return err
	}

	// close the file
	defer sourceFile.Close()

	// destination
	destFile, err := os.Create(dest)
	if err != nil {
		return err
	}

	defer destFile.Close()

	// copy from source to destination
	_, err = io.Copy(destFile, sourceFile)

	if err != nil {
		return err
	}

	fmt.Println("File copied from", src, "to", dest)

	return nil
}

func FileManagerExecute() {
	// create flags to manage functions

	listDirectory := flag.String("list", "", "List all files in the directory")
	createDirFlag := flag.String("create", "", "Create a new directory")
	deleteFileFlag := flag.String("delete", "", "Delete a file")
	copyFileSrc := flag.String("copy-src", "", "Source file to copy")
	copyFileDst := flag.String("copy-dst", "", "Destination to copy file to")
	flag.Parse()

	if *listDirectory != "" {
		// gets value from the flag
		err := ListFiles(*listDirectory)

		if err != nil {
			fmt.Println("Eror listing files:", err)
		}
	} else if *createDirFlag != "" {
		err := CreateNewDirectory(*createDirFlag)

		if err != nil {
			fmt.Println("Error creating directory:", err)
		}
	} else if *deleteFileFlag != "" {
		err := RemoveFile(*deleteFileFlag)

		if err != nil {
			fmt.Println("Error deleting file:", err)
		}
	} else if *copyFileSrc != "" && *copyFileDst != "" {
		err := CopyFile(*copyFileSrc, *copyFileDst)

		if err != nil {
			fmt.Println("Error copying file:", err)
		}
	}

}
