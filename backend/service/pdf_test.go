package service

import (
	"bytes"
	"testing"
)

func TestPDFService_ExtractTextFromPDF_InvalidFile(t *testing.T) {
	s := NewPDFService()
	
	// Create a dummy reader that is NOT a valid PDF
	dummyData := []byte("This is not a PDF file")
	reader := bytes.NewReader(dummyData)
	
	_, err := s.ExtractTextFromPDF(reader, int64(len(dummyData)))
	
	// ledongthuc/pdf should return an error for invalid PDF
	if err == nil {
		t.Error("Expected error for invalid PDF file, got nil")
	}
}

// Note: Integrating a real PDF test requires a valid PDF file. 
// For unit testing purposes without external files, verifying error handling 
// on invalid input is a good baseline.
