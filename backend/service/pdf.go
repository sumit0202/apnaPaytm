package service

import (
	"io"

	"github.com/ledongthuc/pdf"
)

type PDFService struct{}

func NewPDFService() *PDFService {
	return &PDFService{}
}

// ExtractTextFromPDF reads the content of a PDF file and returns the text.
func (s *PDFService) ExtractTextFromPDF(file io.ReaderAt, size int64) (string, error) {
	r, err := pdf.NewReader(file, size)
	if err != nil {
		return "", err
	}

	var content string
	for pageIndex := 1; pageIndex <= r.NumPage(); pageIndex++ {
		p := r.Page(pageIndex)
		if p.V.IsNull() {
			continue
		}
		text, err := p.GetPlainText(nil)
		if err != nil {
			continue // Skip pages with errors
		}
		content += text + "\n"
	}
	return content, nil
}
