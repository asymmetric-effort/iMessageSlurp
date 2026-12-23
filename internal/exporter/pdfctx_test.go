package exporter

import (
	"errors"
	"testing"

	"github.com/signintech/gopdf"
)

func TestPdfCtx_ErrorShortCircuit(t *testing.T) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})

	p := &pdfCtx{
		pdf: pdf,
		err: errors.New("prior error"),
		y:   100,
	}

	// All operations should be no-ops when err is set
	p.setFont("regular", 10)
	if p.err.Error() != "prior error" {
		t.Error("setFont should not modify err")
	}

	p.cell("test")
	if p.err.Error() != "prior error" {
		t.Error("cell should not modify err")
	}

	p.setXY(10, 10)
	if p.err.Error() != "prior error" {
		t.Error("setXY should not modify err")
	}

	p.setTextColor(255, 0, 0)
	if p.err.Error() != "prior error" {
		t.Error("setTextColor should not modify err")
	}

	p.addPage()
	if p.err.Error() != "prior error" {
		t.Error("addPage should not modify err")
	}
	// y should not have changed
	if p.y != 100 {
		t.Errorf("y should still be 100, got %f", p.y)
	}

	p.checkPageBreak(1000)
	if p.err.Error() != "prior error" {
		t.Error("checkPageBreak should not modify err")
	}
}

func TestPdfCtx_AddPage_SetsY(t *testing.T) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})

	p := &pdfCtx{pdf: pdf, y: 500}
	p.addPage()

	if p.y != marginTop {
		t.Errorf("after addPage, y = %f, want %f", p.y, marginTop)
	}
}

func TestPdfCtx_CheckPageBreak_NoBreak(t *testing.T) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage() // need at least one page

	p := &pdfCtx{pdf: pdf, y: marginTop}
	p.checkPageBreak(10) // small height, no break needed
	if p.y != marginTop {
		t.Errorf("y should be unchanged, got %f", p.y)
	}
}

func TestPdfCtx_CheckPageBreak_ForcesBreak(t *testing.T) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})
	pdf.AddPage()

	p := &pdfCtx{pdf: pdf, y: pageHeight - marginBottom - 5}
	p.checkPageBreak(100) // needs more space than available
	if p.y != marginTop {
		t.Errorf("after page break, y = %f, want %f", p.y, marginTop)
	}
}
