package processor

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/nwaples/rardecode"
)

// Extractor handles file extraction from archives
type Extractor struct {
	cacheDir string
}

// NewExtractor creates a new Extractor
func NewExtractor(cacheDir string) (*Extractor, error) {
	// Ensure cache directory exists
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	return &Extractor{
		cacheDir: cacheDir,
	}, nil
}

// Extract extracts files from an archive (zip or rar)
func (e *Extractor) Extract(archivePath string) ([]string, error) {
	ext := strings.ToLower(filepath.Ext(archivePath))

	switch ext {
	case ".zip":
		return e.extractZip(archivePath)
	case ".rar":
		return e.extractRar(archivePath)
	default:
		return nil, fmt.Errorf("unsupported archive format: %s", ext)
	}
}

// extractZip extracts files from a ZIP archive
func (e *Extractor) extractZip(zipPath string) ([]string, error) {
	// Open ZIP file
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open zip file: %w", err)
	}
	defer reader.Close()

	// Create extraction directory
	extractDir := filepath.Join(e.cacheDir, filepath.Base(zipPath)+"_extracted")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create extraction directory: %w", err)
	}

	var extractedFiles []string

	// Extract each file
	for _, file := range reader.File {
		// Skip directories
		if file.FileInfo().IsDir() {
			continue
		}

		// Build destination path
		destPath := filepath.Join(extractDir, file.Name)

		// Create parent directories
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory: %w", err)
		}

		// Extract file
		if err := e.extractZipFile(file, destPath); err != nil {
			return nil, fmt.Errorf("failed to extract %s: %w", file.Name, err)
		}

		// Only add supported file types
		if e.isSupportedFile(destPath) {
			extractedFiles = append(extractedFiles, destPath)
		}
	}

	return extractedFiles, nil
}

// extractZipFile extracts a single file from a ZIP archive
func (e *Extractor) extractZipFile(file *zip.File, destPath string) error {
	// Open file in archive
	srcFile, err := file.Open()
	if err != nil {
		return err
	}
	defer srcFile.Close()

	// Create destination file
	destFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// Copy content
	if _, err := io.Copy(destFile, srcFile); err != nil {
		return err
	}

	return nil
}

// extractRar extracts files from a RAR archive
func (e *Extractor) extractRar(rarPath string) ([]string, error) {
	// Open RAR file
	file, err := os.Open(rarPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open rar file: %w", err)
	}
	defer file.Close()

	// Create RAR reader
	reader, err := rardecode.NewReader(file, "")
	if err != nil {
		return nil, fmt.Errorf("failed to create rar reader: %w", err)
	}

	// Create extraction directory
	extractDir := filepath.Join(e.cacheDir, filepath.Base(rarPath)+"_extracted")
	if err := os.MkdirAll(extractDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create extraction directory: %w", err)
	}

	var extractedFiles []string

	// Extract each file
	for {
		header, err := reader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to read rar header: %w", err)
		}

		// Skip directories
		if header.IsDir {
			continue
		}

		// Build destination path
		destPath := filepath.Join(extractDir, header.Name)

		// Create parent directories
		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory: %w", err)
		}

		// Extract file
		if err := e.extractRarFile(reader, destPath); err != nil {
			return nil, fmt.Errorf("failed to extract %s: %w", header.Name, err)
		}

		// Only add supported file types
		if e.isSupportedFile(destPath) {
			extractedFiles = append(extractedFiles, destPath)
		}
	}

	return extractedFiles, nil
}

// extractRarFile extracts a single file from a RAR archive
func (e *Extractor) extractRarFile(reader *rardecode.Reader, destPath string) error {
	// Create destination file
	destFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer destFile.Close()

	// Copy content
	if _, err := io.Copy(destFile, reader); err != nil {
		return err
	}

	return nil
}

// isSupportedFile checks if the file type is supported for processing
func (e *Extractor) isSupportedFile(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))

	supportedExts := map[string]bool{
		".pdf":  true,
		".ppt":  true,
		".pptx": true,
		".doc":  true,
		".docx": true,
	}

	return supportedExts[ext]
}

// CleanupExtracted removes extracted files from cache
func (e *Extractor) CleanupExtracted(archivePath string) error {
	extractDir := filepath.Join(e.cacheDir, filepath.Base(archivePath)+"_extracted")

	if err := os.RemoveAll(extractDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to cleanup extracted files: %w", err)
	}

	return nil
}
