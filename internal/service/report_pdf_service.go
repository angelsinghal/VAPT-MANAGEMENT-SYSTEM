package service

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/angel/vapt-management-system/internal/model"
	"github.com/jung-kurt/gofpdf"
)

type ReportPDFService struct {
	storageDir string
}

func NewReportPDFService(storageDir string) *ReportPDFService {
	return &ReportPDFService{
		storageDir: storageDir,
	}
}

func (s *ReportPDFService) GeneratePDF(
	report *model.Report,
	task *model.AuditTask,
) (string, error) {

	if report == nil {
		report = &model.Report{}
	}

	if task == nil {
		task = &model.AuditTask{}
	}

	if err := os.MkdirAll(s.storageDir, 0755); err != nil {
		return "", fmt.Errorf("create report storage dir: %w", err)
	}

	filename := fmt.Sprintf(
		"report_%d_%d.pdf",
		task.ID,
		report.ID,
	)

	path := filepath.Join(s.storageDir, filename)

	if err := s.buildPDF(path, report, task); err != nil {
		return "", err
	}

	return path, nil
}

func (s *ReportPDFService) buildPDF(
	path string,
	report *model.Report,
	task *model.AuditTask,
) error {

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 15)

	pdf.AddPage()

	// Title
	pdf.SetFont("Arial", "B", 18)
	pdf.Cell(0, 10, "VAPT Security Assessment Report")
	pdf.Ln(15)

	// Metadata
	pdf.SetFont("Arial", "", 12)

	pdf.Cell(40, 8, "Title:")
	pdf.Cell(0, 8, task.Title)
	pdf.Ln(8)

	pdf.Cell(40, 8, "Target:")
	pdf.Cell(0, 8, task.Scope)
	pdf.Ln(8)

	pdf.Cell(40, 8, "Status:")
	pdf.Cell(0, 8, task.Status)
	pdf.Ln(12)

	// Summary
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Summary")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 12)
	pdf.MultiCell(0, 7, report.Summary, "", "", false)
	pdf.Ln(5)

	// Findings
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Findings")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 12)
	pdf.MultiCell(0, 7, report.Findings, "", "", false)
	pdf.Ln(5)

	// Recommendations
	pdf.SetFont("Arial", "B", 14)
	pdf.Cell(0, 8, "Recommendations")
	pdf.Ln(10)

	pdf.SetFont("Arial", "", 12)
	pdf.MultiCell(0, 7, report.Recommendations, "", "", false)

	if err := pdf.OutputFileAndClose(path); err != nil {
		return fmt.Errorf("generate pdf: %w", err)
	}

	return nil
}