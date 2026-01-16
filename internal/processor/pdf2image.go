package processor

import (
	"fmt"
	"image/jpeg"
	"os"
	"path/filepath"

	"github.com/gen2brain/go-fitz"
)

// PDF2Image handles PDF to image conversion
type PDF2Image struct {
	cacheDir string
	quality  int // JPEG quality (1-100)
	dpi      int // DPI for rendering
}

// NewPDF2Image creates a new PDF2Image converter
func NewPDF2Image(cacheDir string) (*PDF2Image, error) {
	// Ensure cache directory exists
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	return &PDF2Image{
		cacheDir: cacheDir,
		quality:  85,  // Default JPEG quality
		dpi:      150, // Default DPI
	}, nil
}

// SetQuality sets the JPEG quality (1-100)
func (p *PDF2Image) SetQuality(quality int) {
	if quality < 1 {
		quality = 1
	}
	if quality > 100 {
		quality = 100
	}
	p.quality = quality
}

// SetDPI sets the rendering DPI
func (p *PDF2Image) SetDPI(dpi int) {
	if dpi < 72 {
		dpi = 72
	}
	if dpi > 300 {
		dpi = 300
	}
	p.dpi = dpi
}

// Convert converts a PDF file to images (one per page)
func (p *PDF2Image) Convert(pdfPath string) ([]string, error) {
	// Verify PDF file exists
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("PDF file does not exist: %s", pdfPath)
	}

	// Open PDF document
	doc, err := fitz.New(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer doc.Close()

	// Get number of pages
	pageCount := doc.NumPage()
	if pageCount == 0 {
		return nil, fmt.Errorf("PDF has no pages")
	}

	// Create output directory for this PDF
	baseName := filepath.Base(pdfPath)
	outputDir := filepath.Join(p.cacheDir, baseName+"_images")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	var imagePaths []string

	// Convert each page to image
	for i := 0; i < pageCount; i++ {
		imagePath, err := p.convertPage(doc, i, outputDir)
		if err != nil {
			return nil, fmt.Errorf("failed to convert page %d: %w", i+1, err)
		}
		imagePaths = append(imagePaths, imagePath)
	}

	return imagePaths, nil
}

// convertPage converts a single PDF page to an image
func (p *PDF2Image) convertPage(doc *fitz.Document, pageNum int, outputDir string) (string, error) {
	// Render page as image
	img, err := doc.Image(pageNum)
	if err != nil {
		return "", fmt.Errorf("failed to render page: %w", err)
	}

	// Generate output filename
	outputPath := filepath.Join(outputDir, fmt.Sprintf("page_%03d.jpg", pageNum+1))

	// Create output file
	file, err := os.Create(outputPath)
	if err != nil {
		return "", fmt.Errorf("failed to create output file: %w", err)
	}
	defer file.Close()

	// Encode as JPEG
	opts := &jpeg.Options{Quality: p.quality}
	if err := jpeg.Encode(file, img, opts); err != nil {
		return "", fmt.Errorf("failed to encode image: %w", err)
	}

	return outputPath, nil
}

// ConvertSinglePage converts a specific page of a PDF to an image
func (p *PDF2Image) ConvertSinglePage(pdfPath string, pageNum int) (string, error) {
	// Verify PDF file exists
	if _, err := os.Stat(pdfPath); os.IsNotExist(err) {
		return "", fmt.Errorf("PDF file does not exist: %s", pdfPath)
	}

	// Open PDF document
	doc, err := fitz.New(pdfPath)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer doc.Close()

	// Validate page number
	if pageNum < 0 || pageNum >= doc.NumPage() {
		return "", fmt.Errorf("invalid page number: %d (total pages: %d)", pageNum, doc.NumPage())
	}

	// Create output directory
	baseName := filepath.Base(pdfPath)
	outputDir := filepath.Join(p.cacheDir, baseName+"_images")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create output directory: %w", err)
	}

	// Convert the page
	return p.convertPage(doc, pageNum, outputDir)
}

// GetPageCount returns the number of pages in a PDF
func (p *PDF2Image) GetPageCount(pdfPath string) (int, error) {
	doc, err := fitz.New(pdfPath)
	if err != nil {
		return 0, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer doc.Close()

	return doc.NumPage(), nil
}

// Cleanup removes converted images from cache
func (p *PDF2Image) Cleanup(pdfPath string) error {
	baseName := filepath.Base(pdfPath)
	outputDir := filepath.Join(p.cacheDir, baseName+"_images")

	if err := os.RemoveAll(outputDir); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to cleanup images: %w", err)
	}

	return nil
}
