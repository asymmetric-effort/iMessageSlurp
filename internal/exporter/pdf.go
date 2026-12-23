package exporter

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/asymmetric-effort/iMessageSlurp/internal/attachment"
	"github.com/asymmetric-effort/iMessageSlurp/internal/db"
	"github.com/asymmetric-effort/iMessageSlurp/internal/forensic"
	"github.com/signintech/gopdf"
)

const (
	pageWidth    = 595.28 // A4 width in points
	pageHeight   = 841.89 // A4 height in points
	marginLeft   = 40.0
	marginRight  = 40.0
	marginTop    = 50.0
	marginBottom = 50.0
	lineHeight   = 14.0
	contentWidth = pageWidth - marginLeft - marginRight
)

// PDFGenerator defines the interface for PDF generation (for testing).
type PDFGenerator interface {
	Generate(messages []db.ExportMessage, contact string, outputPath string, manifest *forensic.ExportManifest) error
}

// Exporter generates forensic PDF exports.
// ProgressFunc is called during export with the current message index
// and total count. Implementations should write to stderr.
type ProgressFunc func(current, total int)

// Exporter generates forensic PDF exports.
type Exporter struct {
	formatter      *Formatter
	attachReader   *attachment.Reader
	version        string
	commit         string
	fontData       []byte
	fontBoldData   []byte
	fontMonoData   []byte
	attachWarnings []string
	progressFn     ProgressFunc
}

// NewExporter creates a new PDF exporter.
func NewExporter(formatter *Formatter, attachReader *attachment.Reader, version, commit string,
	fontData, fontBoldData, fontMonoData []byte) *Exporter {
	return &Exporter{
		formatter:    formatter,
		attachReader: attachReader,
		version:      version,
		commit:       commit,
		fontData:     fontData,
		fontBoldData: fontBoldData,
		fontMonoData: fontMonoData,
	}
}

// SetProgressFunc sets a callback invoked per message during export.
func (e *Exporter) SetProgressFunc(fn ProgressFunc) {
	e.progressFn = fn
}

// AttachmentWarnings returns warnings accumulated during the last Generate call.
func (e *Exporter) AttachmentWarnings() []string {
	return e.attachWarnings
}

// ResetWarnings clears accumulated attachment warnings (call between exports in --all mode).
func (e *Exporter) ResetWarnings() {
	e.attachWarnings = nil
}

// pdfCtx wraps gopdf.GoPdf with an error accumulator to reduce boilerplate.
// Once an error occurs, all subsequent operations are no-ops.
type pdfCtx struct {
	pdf *gopdf.GoPdf
	err error
	y   float64
}

func (p *pdfCtx) setFont(family string, size float64) {
	if p.err != nil {
		return
	}
	p.err = p.pdf.SetFont(family, "", size)
}

func (p *pdfCtx) cell(text string) {
	if p.err != nil {
		return
	}
	p.err = p.pdf.Cell(nil, text)
}

func (p *pdfCtx) setXY(x, y float64) {
	if p.err != nil {
		return
	}
	p.pdf.SetXY(x, y)
}

func (p *pdfCtx) setTextColor(r, g, b uint8) {
	if p.err != nil {
		return
	}
	p.pdf.SetTextColor(r, g, b)
}

func (p *pdfCtx) addPage() {
	if p.err != nil {
		return
	}
	p.pdf.AddPage()
	p.y = marginTop
}

func (p *pdfCtx) checkPageBreak(neededHeight float64) {
	if p.err != nil {
		return
	}
	if p.y+neededHeight > pageHeight-marginBottom {
		p.addPage()
	}
}

// buildPDF assembles the PDF content and returns the pdfCtx and gopdf instance.
func (e *Exporter) buildPDF(messages []db.ExportMessage, contact string, manifest *forensic.ExportManifest) (*gopdf.GoPdf, error) {
	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})

	p := &pdfCtx{pdf: pdf}

	e.addFonts(p)
	if p.err != nil {
		return nil, fmt.Errorf("add fonts: %w", p.err)
	}

	e.writeCoverPage(p, contact, messages, manifest)
	e.writeMessages(p, messages, manifest)

	// Record attachment warnings in manifest before writing manifest page
	manifest.AttachmentWarnings = e.attachWarnings

	e.writeManifestPage(p, manifest)

	return pdf, p.err
}

// Generate creates a forensic PDF for the given messages.
func (e *Exporter) Generate(messages []db.ExportMessage, contact string, outputPath string, manifest *forensic.ExportManifest) error {
	pdf, err := e.buildPDF(messages, contact, manifest)
	if err != nil {
		return err
	}
	if err := pdf.WritePdf(outputPath); err != nil {
		return fmt.Errorf("write PDF: %w", err)
	}
	return nil
}

func (e *Exporter) addFonts(p *pdfCtx) {
	if p.err = p.pdf.AddTTFFontData("regular", e.fontData); p.err != nil {
		return
	}
	if p.err = p.pdf.AddTTFFontData("bold", e.fontBoldData); p.err != nil {
		return
	}
	p.err = p.pdf.AddTTFFontData("mono", e.fontMonoData)
}

func (e *Exporter) writeCoverPage(p *pdfCtx, contact string, messages []db.ExportMessage, manifest *forensic.ExportManifest) {
	p.addPage()

	// Title
	p.setFont("bold", 24)
	p.setXY(marginLeft, marginTop+20)
	p.cell("iMessage Conversation Export")

	// Forensic warning
	p.setFont("bold", 12)
	p.setTextColor(200, 0, 0)
	p.setXY(marginLeft, marginTop+55)
	p.cell("FORENSIC EXPORT - DO NOT MODIFY")
	p.setTextColor(0, 0, 0)

	// Metadata
	p.setFont("regular", 11)

	y := marginTop + 90.0
	lines := []string{
		fmt.Sprintf("Contact: %s", contact),
		fmt.Sprintf("Export Time: %s", manifest.ExportTime.Format("2006-01-02 15:04:05 UTC")),
		fmt.Sprintf("Tool Version: %s (%s)", e.version, e.commit),
		fmt.Sprintf("Source Database: %s", manifest.SourceDB.Path),
		fmt.Sprintf("Source DB SHA256: %s", manifest.SourceDB.SHA256),
		fmt.Sprintf("Source DB Size: %s", FormatBytes(manifest.SourceDB.SizeBytes)),
		fmt.Sprintf("Total Messages: %d", len(messages)),
	}

	if len(messages) > 0 {
		earliest := e.formatter.FormatTimestamp(messages[0].Date)
		latest := e.formatter.FormatTimestamp(messages[len(messages)-1].Date)
		lines = append(lines, fmt.Sprintf("Date Range: %s to %s", earliest, latest))
	}

	for _, line := range lines {
		p.setXY(marginLeft, y)
		p.cell(line)
		y += lineHeight + 4
	}
}

func (e *Exporter) writeMessages(p *pdfCtx, messages []db.ExportMessage, manifest *forensic.ExportManifest) {
	p.addPage()
	total := len(messages)

	for i, msg := range messages {
		if e.progressFn != nil {
			e.progressFn(i+1, total)
		}
		neededHeight := e.estimateMessageHeight(msg)
		p.checkPageBreak(neededHeight)

		// Timestamp
		p.setFont("regular", 8)
		p.setTextColor(128, 128, 128)
		p.setXY(marginLeft, p.y)
		p.cell(e.formatter.FormatTimestamp(msg.Date))
		p.y += lineHeight - 2

		// Sender
		p.setFont("bold", 10)
		p.setTextColor(0, 0, 0)
		xOffset := marginLeft
		if msg.IsFromMe == 1 {
			xOffset += 20
			p.setTextColor(0, 0, 160)
		}
		p.setXY(xOffset, p.y)
		p.cell(e.formatter.FormatSender(msg) + ":")
		p.y += lineHeight

		// Message text — use DisplayText() which falls back to attributedBody
		p.setFont("regular", 10)
		p.setTextColor(0, 0, 0)
		displayText := msg.DisplayText()
		if displayText != nil {
			e.writeMessageText(p, *displayText, xOffset)
		} else {
			p.setXY(xOffset, p.y)
			p.setTextColor(128, 128, 128)
			p.cell("(no text content)")
			p.setTextColor(0, 0, 0)
			p.y += lineHeight
		}

		// Attachments
		for _, att := range msg.Attachments {
			p.checkPageBreak(lineHeight * 4)
			e.writeAttachment(p, att, xOffset, manifest)
		}

		// GUID
		p.setFont("mono", 6)
		p.setTextColor(180, 180, 180)
		p.setXY(marginLeft, p.y)
		p.cell(fmt.Sprintf("GUID: %s", msg.GUID))
		p.setTextColor(0, 0, 0)
		p.y += lineHeight + 4
	}
}

func (e *Exporter) writeMessageText(p *pdfCtx, text string, xOffset float64) {
	text = SanitizeText(text)
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		p.checkPageBreak(lineHeight)
		p.setXY(xOffset, p.y)
		if p.err != nil {
			return
		}
		wrapped, err := p.pdf.SplitTextWithWordWrap(line, contentWidth-xOffset+marginLeft)
		if err != nil || len(wrapped) == 0 {
			p.cell(line)
			p.y += lineHeight
		} else {
			for _, wLine := range wrapped {
				p.checkPageBreak(lineHeight)
				p.setXY(xOffset, p.y)
				p.cell(wLine)
				p.y += lineHeight
			}
		}
	}
}

func (e *Exporter) writeAttachment(p *pdfCtx, att db.Attachment, xOffset float64, manifest *forensic.ExportManifest) {
	name := "(unnamed)"
	if att.TransferName != nil {
		name = SanitizeText(*att.TransferName)
	}
	mimeType := ""
	if att.MIMEType != nil {
		mimeType = SanitizeText(*att.MIMEType)
	}

	var info attachment.AttachmentInfo
	var imgData []byte
	if att.Filename != nil && e.attachReader != nil {
		data, attInfo, err := e.attachReader.Read(*att.Filename, mimeType)
		if err == nil {
			info = attInfo
			manifest.AddAttachment(attInfo.AbsolutePath, attInfo.SHA256, attInfo.SizeBytes)
			if isEmbeddableImage(mimeType) {
				if isHEIC(mimeType) {
					converted, convErr := convertHEICToJPEG(attInfo.AbsolutePath)
					if convErr == nil {
						imgData = converted
					}
				} else {
					imgData = data
				}
			}
		} else {
			info = attInfo
			e.attachWarnings = append(e.attachWarnings, fmt.Sprintf("%s: %v", name, err))
		}
	}

	boxY := p.y
	p.setFont("regular", 9)
	p.setTextColor(60, 60, 60)

	// Try embedding image
	if imgData != nil {
		e.embedImage(p, imgData, xOffset)
	}

	// Attachment metadata
	p.setXY(xOffset+5, p.y)
	p.cell(fmt.Sprintf("Attachment: %s", name))
	p.y += lineHeight

	p.setXY(xOffset+5, p.y)
	p.cell(fmt.Sprintf("Size: %s  |  Type: %s", FormatBytes(att.TotalBytes), mimeType))
	p.y += lineHeight

	if info.SHA256 != "" {
		p.setXY(xOffset+5, p.y)
		p.cell(fmt.Sprintf("SHA256: %s", info.SHA256))
		p.y += lineHeight
	} else if !info.Exists {
		p.setXY(xOffset+5, p.y)
		p.setTextColor(200, 0, 0)
		p.cell("[Attachment file not found at export time]")
		p.setTextColor(0, 0, 0)
		p.y += lineHeight
	}

	// Border
	if p.err == nil {
		p.pdf.SetLineWidth(0.5)
		p.pdf.SetStrokeColor(180, 180, 180)
		p.pdf.RectFromUpperLeftWithStyle(xOffset, boxY-2, contentWidth-xOffset+marginLeft, p.y-boxY+4, "D")
		p.pdf.SetStrokeColor(0, 0, 0)
	}

	p.y += 4
	p.setTextColor(0, 0, 0)
}

func (e *Exporter) embedImage(p *pdfCtx, imgData []byte, xOffset float64) {
	if p.err != nil {
		return
	}
	img, _, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return
	}

	bounds := img.Bounds()
	imgW := float64(bounds.Dx())
	imgH := float64(bounds.Dy())
	maxW := 200.0
	maxH := 150.0
	scale := minFloat(maxW/imgW, maxH/imgH, 1.0)
	thumbW := imgW * scale
	thumbH := imgH * scale

	p.checkPageBreak(thumbH + lineHeight*4)

	imgHolder, _ := gopdf.ImageHolderByReader(bytes.NewReader(imgData))
	_ = p.pdf.ImageByHolder(imgHolder, xOffset+5, p.y, &gopdf.Rect{W: thumbW, H: thumbH})
	p.y += thumbH + 4
}

func (e *Exporter) writeManifestPage(p *pdfCtx, manifest *forensic.ExportManifest) {
	p.addPage()

	p.setFont("bold", 16)
	p.setXY(marginLeft, marginTop)
	p.cell("Export Manifest")

	p.setFont("mono", 7)

	manifestJSON, _ := manifest.JSON() // JSON encoding of plain structs cannot fail

	p.y = marginTop + 30.0
	lines := strings.Split(string(manifestJSON), "\n")
	for _, line := range lines {
		p.checkPageBreak(10)
		p.setXY(marginLeft, p.y)
		p.cell(line)
		p.y += 10
	}

	// Manifest hash
	p.y += 10
	manifestHash := forensic.HashBytes(manifestJSON)
	p.setFont("bold", 8)
	p.checkPageBreak(lineHeight)
	p.setXY(marginLeft, p.y)
	p.cell(fmt.Sprintf("Manifest SHA256: %s", manifestHash))
}

func (e *Exporter) estimateMessageHeight(msg db.ExportMessage) float64 {
	h := lineHeight * 3 // timestamp + sender + guid
	displayText := msg.DisplayText()
	if displayText != nil {
		lines := strings.Count(*displayText, "\n") + 1
		h += float64(lines) * lineHeight
	} else {
		h += lineHeight
	}
	h += float64(len(msg.Attachments)) * lineHeight * 4
	return h
}

func isEmbeddableImage(mimeType string) bool {
	switch strings.ToLower(mimeType) {
	case "image/jpeg", "image/jpg", "image/png", "image/gif":
		return true
	case "image/heic", "image/heif":
		return true // will be converted via sips
	default:
		return false
	}
}

func isHEIC(mimeType string) bool {
	mt := strings.ToLower(mimeType)
	return mt == "image/heic" || mt == "image/heif"
}

// convertHEICToJPEG uses macOS sips to convert HEIC to JPEG.
// Returns the JPEG bytes, or an error if sips is unavailable.
func convertHEICToJPEG(heicPath string) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "imessageslurp-heic-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	jpegPath := filepath.Join(tmpDir, "converted.jpeg")
	cmd := exec.Command("sips", "-s", "format", "jpeg", heicPath, "--out", jpegPath)
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("sips conversion failed: %w", err)
	}

	return os.ReadFile(jpegPath)
}

func minFloat(vals ...float64) float64 {
	m := vals[0]
	for _, v := range vals[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

// WriteTo generates the PDF and writes it to w.
func (e *Exporter) WriteTo(w io.Writer, messages []db.ExportMessage, contact string, manifest *forensic.ExportManifest) error {
	pdf, err := e.buildPDF(messages, contact, manifest)
	if err != nil {
		return err
	}
	_, err = pdf.WriteTo(w)
	return err
}
