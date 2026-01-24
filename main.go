// Package main implements a command-line tool for creating timestamped ZIP archives of directories.
// The tool recursively archives all regular files from a source directory into a ZIP file
// with a filename format of YYYY-MM-DD_UNIXMILLIS.zip in the specified output directory.
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// main is the entry point for the stashd archival tool.
// It accepts an optional --verbose flag followed by two required arguments:
// a source directory path to archive and an output directory path for the ZIP file.
// The program creates a ZIP archive containing all regular files from the source directory,
// excluding directories and symbolic links. The archive filename includes the current
// UTC date and Unix millisecond timestamp.
func main() {
	verbose := false
	var sourceDir string
	var outputDir string

	switch len(os.Args) {
	case 3:
		sourceDir = os.Args[1]
		outputDir = os.Args[2]
	case 4:
		if os.Args[1] != "--verbose" {
			fmt.Println("Usage: stashd [--verbose] <SOURCE_DIR_PATH> <OUTPUT_DIR_PATH>")
			fmt.Println("Note: --verbose must appear before the two path arguments")
			os.Exit(1)
		}
		verbose = true
		sourceDir = os.Args[2]
		outputDir = os.Args[3]
	default:
		fmt.Println("Usage: stashd [--verbose] <SOURCE_DIR_PATH> <OUTPUT_DIR_PATH>")
		fmt.Println("Note: --verbose must appear before the two path arguments")
		os.Exit(1)
	}

	sourceDir = filepath.Clean(sourceDir)
	outputDir = filepath.Clean(outputDir)

	sourceInfo, err := os.Stat(sourceDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: source directory does not exist: %s\n", sourceDir)
		} else {
			fmt.Printf("Error: cannot access source directory: %s\n", err)
		}
		os.Exit(1)
	}
	if !sourceInfo.IsDir() {
		fmt.Printf("Error: %s is not a directory\n", sourceDir)
		os.Exit(1)
	}

	outputInfo, err := os.Stat(outputDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("Error: output directory does not exist: %s\n", outputDir)
		} else {
			fmt.Printf("Error: cannot access output directory: %s\n", err)
		}
		os.Exit(1)
	}
	if !outputInfo.IsDir() {
		fmt.Printf("Error: %s is not a directory\n", outputDir)
		os.Exit(1)
	}

	now := time.Now().UTC()
	dateString := now.Format("2006-01-02")
	unixMillis := now.UnixMilli()
	zipFilename := fmt.Sprintf("%s_%d.zip", dateString, unixMillis)
	zipPath := filepath.Join(outputDir, zipFilename)

	zipFile, err := os.Create(zipPath)
	if err != nil {
		fmt.Printf("Error: cannot create ZIP file: %s\n", err)
		os.Exit(1)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	copyBuf := make([]byte, 128*1024)

	err = filepath.WalkDir(sourceDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return fmt.Errorf("error accessing path %s: %w", path, err)
		}

		if d.IsDir() {
			return nil
		}

		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}

		relativePath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return fmt.Errorf("error calculating relative path for %s: %w", path, err)
		}
		relativePath = filepath.ToSlash(relativePath)

		if verbose {
			fmt.Println(relativePath)
		}

		zipEntry, err := zipWriter.Create(relativePath)
		if err != nil {
			return fmt.Errorf("error creating ZIP entry for %s: %w", relativePath, err)
		}

		sourceFile, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("Error reading file %s: %w", path, err)
		}

		_, copyErr := io.CopyBuffer(zipEntry, sourceFile, copyBuf)
		closeErr := sourceFile.Close()
		if copyErr != nil {
			return fmt.Errorf("error writing file %s to ZIP: %w", path, copyErr)
		}
		if closeErr != nil {
			return fmt.Errorf("error closing file %s: %w", path, closeErr)
		}

		return nil
	})

	if err != nil {
		fmt.Printf("Error: %s\n", err)
		zipWriter.Close()
		zipFile.Close()
		os.Exit(1)
	}

	fmt.Printf("\nArchive created successfully: %s\n", zipPath)
}
