package core

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Run is the entry point for merging text files from inputPaths into a single outputPath.
// It collects valid text files, skips .git and the output file itself, deduplicates paths,
// adds a header with each file's relative path, and appends their content.
func Run(inputPaths []string, outputPath string) error {
	fmt.Println("Output file:", outputPath)

	absOutput, err := filepath.Abs(outputPath)
	if err != nil {
		return fmt.Errorf("failed to resolve output path: %w", err)
	}

	seen := make(map[string]struct{})
	var allFiles []string

	// Collect all valid text files from each input path (file or directory).
	for _, path := range inputPaths {
		files, err := collectTextFiles(path, absOutput, seen)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: skipping %s: %v\n", path, err)
			continue
		}
		allFiles = append(allFiles, files...)
	}

	// Abort if no text files were found.
	if len(allFiles) == 0 {
		return fmt.Errorf("no textual files found in input paths")
	}

	// Open the output file for writing (overwrites if it exists).
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Process each file: write header and content to output.
	for _, file := range allFiles {
		relPath, err := filepath.Rel(".", file)
		if err != nil {
			relPath = file
		}
		fmt.Println("Merging:", relPath)

		header := fmt.Sprintf("==== %s ====\n", relPath)
		if _, err := outFile.WriteString(header); err != nil {
			return err
		}

		if err := copyFileTo(outFile, file); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to read %s: %v\n", file, err)
			continue
		}

		if _, err := outFile.WriteString("\n\n"); err != nil {
			return err
		}
	}

	fmt.Println("Done.")
	return nil
}

// collectTextFiles handles both files and directories while skipping absOutput and duplicates.
func collectTextFiles(path, absOutput string, seen map[string]struct{}) ([]string, error) {
	var files []string

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat error for path %q: %w", path, err)
	}

	if !info.IsDir() {
		addIfValidTextFile(path, absOutput, seen, &files)
		return files, nil
	}

	if err := collectTextFilesRecursive(path, absOutput, seen, &files); err != nil {
		return nil, err
	}

	return files, nil
}

func collectTextFilesRecursive(dir, absOutput string, seen map[string]struct{}, out *[]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read dir error for %q: %w", dir, err)
	}

	for _, entry := range entries {
		childPath := filepath.Join(dir, entry.Name())

		if entry.IsDir() {
			if entry.Name() == ".git" {
				continue
			}
			if err := collectTextFilesRecursive(childPath, absOutput, seen, out); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: skipping subdir %q: %v\n", childPath, err)
			}
			continue
		}

		addIfValidTextFile(childPath, absOutput, seen, out)
	}

	return nil
}

func addIfValidTextFile(path, absOutput string, seen map[string]struct{}, out *[]string) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return
	}
	if absPath == absOutput {
		return
	}
	if _, exists := seen[absPath]; exists {
		return
	}

	ok, err := IsTextFile(path)
	if err == nil && ok {
		seen[absPath] = struct{}{}
		*out = append(*out, path)
	}
}

// copyFileTo reads the contents of the file at 'path' and writes it to 'dst'.
func copyFileTo(dst io.Writer, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open file %q: %w", path, err)
	}
	defer file.Close()

	written, err := io.Copy(dst, file)
	if err != nil {
		return fmt.Errorf("failed to copy content from %q: %w", path, err)
	}

	if written == 0 {
		fmt.Fprintf(os.Stderr, "Warning: file %q is empty\n", path)
	}

	return nil
}
