package processor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/unidoc/unioffice/document"
	"github.com/unidoc/unioffice/presentation"
)

// Converter handles document format conversion
type Converter struct {
	cacheDir string
}

// NewConverter creates a new Converter
func NewConverter(cacheDir string) (*Converter, error) {
	// Ensure cache directory exists
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	return &Converter{
		cacheDir: cacheDir,
	}, nil
}

// ConvertToPDF converts a document (Word/PPT) to PDF
func (c *Converter) ConvertToPDF(inputPath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(inputPath))

	switch ext {
	case ".doc", ".docx":
		return c.convertWordToPDF(inputPath)
	case ".ppt", ".pptx":
		return c.convertPPTToPDF(inputPath)
	case ".pdf":
		// Already PDF, return as-is
		return inputPath, nil
	default:
		return "", fmt.Errorf("unsupported document format: %s", ext)
	}
}

// convertWordToPDF converts a Word document to PDF
func (c *Converter) convertWordToPDF(wordPath string) (string, error) {
	// Note: unioffice does not directly support Word to PDF conversion
	// This is a placeholder implementation that would require additional libraries
	// For production use, consider using external tools like LibreOffice, Pandoc, or cloud APIs

	// For now, we'll use a workaround approach:
	// 1. Read the Word document
	// 2. Extract text and images
	// 3. Create a simple PDF (this would need a PDF generation library)

	doc, err := document.Open(wordPath)
	if err != nil {
		return "", fmt.Errorf("failed to open word document: %w", err)
	}
	defer doc.Close()

	// Generate output PDF path
	_ = filepath.Join(c.cacheDir, strings.TrimSuffix(filepath.Base(wordPath), filepath.Ext(wordPath))+".pdf")

	// TODO: Implement actual Word to PDF conversion
	// For now, return error indicating this needs external tool
	return "", fmt.Errorf("word to PDF conversion requires external tool (LibreOffice/Pandoc)")
}

// convertPPTToPDF converts a PowerPoint presentation to PDF
func (c *Converter) convertPPTToPDF(pptPath string) (string, error) {
	// Note: unioffice does not directly support PPT to PDF conversion
	// This is a placeholder implementation

	ppt, err := presentation.Open(pptPath)
	if err != nil {
		return "", fmt.Errorf("failed to open presentation: %w", err)
	}
	defer ppt.Close()

	// Generate output PDF path
	_ = filepath.Join(c.cacheDir, strings.TrimSuffix(filepath.Base(pptPath), filepath.Ext(pptPath))+".pdf")

	// TODO: Implement actual PPT to PDF conversion
	// For now, return error indicating this needs external tool
	return "", fmt.Errorf("PPT to PDF conversion requires external tool (LibreOffice/Pandoc)")
}

// ConvertToPDFWithLibreOffice converts document to PDF using LibreOffice command line
// This is a more practical approach for production use
func (c *Converter) ConvertToPDFWithLibreOffice(inputPath string) (string, error) {
	ext := strings.ToLower(filepath.Ext(inputPath))

	// Check if already PDF
	if ext == ".pdf" {
		return inputPath, nil
	}

	// Verify file exists
	if _, err := os.Stat(inputPath); os.IsNotExist(err) {
		return "", fmt.Errorf("input file does not exist: %s", inputPath)
	}

	// Generate output PDF path
	_ = filepath.Join(c.cacheDir, strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath))+".pdf")

	// Note: This would execute LibreOffice command line tool
	// Example command: libreoffice --headless --convert-to pdf --outdir <cache_dir> <input_file>
	// For implementation, use exec.Command to run the conversion

	// For now, return an error indicating manual setup needed
	return "", fmt.Errorf("document conversion requires LibreOffice or similar tool to be installed")
}

// CleanupConverted removes converted files from cache
func (c *Converter) CleanupConverted(pdfPath string) error {
	if err := os.Remove(pdfPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to cleanup converted file: %w", err)
	}

	return nil
}

// GetSupportedFormats returns list of supported document formats
func (c *Converter) GetSupportedFormats() []string {
	return []string{".doc", ".docx", ".ppt", ".pptx", ".pdf"}
}
