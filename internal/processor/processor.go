package processor

import (
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"qiwei-doctor-bot/internal/database"
	"qiwei-doctor-bot/internal/watcher"
)

// Processor handles the main file processing logic
type Processor struct {
	cacheDir  string
	extractor *Extractor
	converter *Converter
	pdf2image *PDF2Image
}

// NewProcessor creates a new Processor
func NewProcessor(cacheDir string) (*Processor, error) {
	// Ensure cache directory exists
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create cache directory: %w", err)
	}

	extractor, err := NewExtractor(cacheDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create extractor: %w", err)
	}

	converter, err := NewConverter(cacheDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create converter: %w", err)
	}

	pdf2image, err := NewPDF2Image(cacheDir)
	if err != nil {
		return nil, fmt.Errorf("failed to create pdf2image: %w", err)
	}

	return &Processor{
		cacheDir:  cacheDir,
		extractor: extractor,
		converter: converter,
		pdf2image: pdf2image,
	}, nil
}

// ProcessFile processes a file based on its type
func (p *Processor) ProcessFile(filePath string) error {
	log.Printf("Starting to process file: %s", filePath)

	// Get file type
	fileType := p.getFileType(filePath)

	// Create task record
	taskID := uuid.New().String()
	task := &database.Task{
		ID:       taskID,
		FileName: filepath.Base(filePath),
		FilePath: filePath,
		FileType: fileType,
		Status:   "pending",
	}

	if err := database.CreateTask(task); err != nil {
		return fmt.Errorf("failed to create task: %w", err)
	}

	// Create .processing marker
	if err := watcher.CreateMarkerFile(filePath, "processing"); err != nil {
		log.Printf("Warning: failed to create processing marker: %v", err)
	}

	// Update task status to processing
	if err := database.UpdateTaskStarted(taskID); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	startTime := time.Now()

	// Process based on file type
	var err error
	var images []string

	switch fileType {
	case "zip", "rar":
		images, err = p.processArchive(filePath)
	case "ppt", "pptx", "doc", "docx":
		images, err = p.processDocument(filePath)
	case "pdf":
		images, err = p.processPDF(filePath)
	default:
		err = fmt.Errorf("unsupported file type: %s", fileType)
	}

	duration := time.Since(startTime).Milliseconds()

	if err != nil {
		// Mark task as failed
		database.UpdateTaskFailed(taskID, err.Error(), duration)
		watcher.RemoveMarkerFile(filePath, "processing")
		return err
	}

	// At this point, images are ready for AI processing
	// For now, we'll just log the images and mark as completed
	// AI processing will be implemented in Phase 3

	log.Printf("Generated %d images for processing: %s", len(images), filePath)

	// Encode images to base64 for storage (placeholder)
	imageData := p.encodeImages(images)

	// Mark task as completed (without AI processing for now)
	extractedData := fmt.Sprintf(`{"images": %d, "status": "ready_for_ai"}`, len(imageData))
	database.UpdateTaskCompleted(taskID, extractedData, "", duration)

	// Create .done marker
	if err := watcher.CreateMarkerFile(filePath, "done"); err != nil {
		log.Printf("Warning: failed to create done marker: %v", err)
	}

	// Remove .processing marker
	watcher.RemoveMarkerFile(filePath, "processing")

	// Cleanup temporary files
	p.cleanup(filePath, fileType, images)

	log.Printf("Successfully processed file: %s (duration: %dms)", filePath, duration)
	return nil
}

// processArchive processes zip/rar files
func (p *Processor) processArchive(archivePath string) ([]string, error) {
	log.Printf("Extracting archive: %s", archivePath)

	// Extract files
	extractedFiles, err := p.extractor.Extract(archivePath)
	if err != nil {
		return nil, fmt.Errorf("failed to extract archive: %w", err)
	}

	if len(extractedFiles) == 0 {
		return nil, fmt.Errorf("no supported files found in archive")
	}

	log.Printf("Extracted %d files from archive", len(extractedFiles))

	// Process each extracted file
	var allImages []string
	for _, file := range extractedFiles {
		fileType := p.getFileType(file)

		var images []string
		var err error

		if fileType == "pdf" {
			images, err = p.processPDF(file)
		} else {
			images, err = p.processDocument(file)
		}

		if err != nil {
			log.Printf("Warning: failed to process %s: %v", file, err)
			continue
		}

		allImages = append(allImages, images...)
	}

	return allImages, nil
}

// processDocument processes Word/PPT files
func (p *Processor) processDocument(docPath string) ([]string, error) {
	log.Printf("Converting document to PDF: %s", docPath)

	// Convert to PDF
	pdfPath, err := p.converter.ConvertToPDF(docPath)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to PDF: %w", err)
	}

	// Convert PDF to images
	return p.processPDF(pdfPath)
}

// processPDF processes PDF files
func (p *Processor) processPDF(pdfPath string) ([]string, error) {
	log.Printf("Converting PDF to images: %s", pdfPath)

	// Convert PDF to images
	images, err := p.pdf2image.Convert(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("failed to convert PDF to images: %w", err)
	}

	if len(images) == 0 {
		return nil, fmt.Errorf("no images generated from PDF")
	}

	log.Printf("Generated %d images from PDF", len(images))
	return images, nil
}

// getFileType extracts file type from path
func (p *Processor) getFileType(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	return strings.TrimPrefix(ext, ".")
}

// encodeImages converts image files to base64 (for AI processing later)
func (p *Processor) encodeImages(imagePaths []string) []string {
	var encoded []string

	for _, imagePath := range imagePaths {
		data, err := os.ReadFile(imagePath)
		if err != nil {
			log.Printf("Warning: failed to read image %s: %v", imagePath, err)
			continue
		}

		encoded = append(encoded, base64.StdEncoding.EncodeToString(data))
	}

	return encoded
}

// cleanup removes temporary files
func (p *Processor) cleanup(originalPath, fileType string, images []string) {
	// Clean up images
	for _, img := range images {
		dir := filepath.Dir(img)
		if strings.Contains(dir, p.cacheDir) {
			os.RemoveAll(dir)
			break // Only need to remove once per directory
		}
	}

	// Clean up extracted files for archives
	if fileType == "zip" || fileType == "rar" {
		p.extractor.CleanupExtracted(originalPath)
	}
}

// CleanupCache removes all files from cache directory
func (p *Processor) CleanupCache() error {
	entries, err := os.ReadDir(p.cacheDir)
	if err != nil {
		return fmt.Errorf("failed to read cache directory: %w", err)
	}

	for _, entry := range entries {
		path := filepath.Join(p.cacheDir, entry.Name())
		if err := os.RemoveAll(path); err != nil {
			log.Printf("Warning: failed to remove %s: %v", path, err)
		}
	}

	log.Printf("Cache directory cleaned: %s", p.cacheDir)
	return nil
}
