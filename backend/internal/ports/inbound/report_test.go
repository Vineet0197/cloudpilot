package inbound

import (
	"context"
	"testing"
)

type reportUseCaseStub struct{}

func (reportUseCaseStub) BuildIncidentReport(context.Context, BuildIncidentReportQuery) (Report, error) {
	return Report{}, nil
}

func TestReportUseCaseContract(t *testing.T) {
	var _ ReportUseCase = reportUseCaseStub{}
}

func TestReportFormatValidation(t *testing.T) {
	if !ReportFormatMarkdown.IsValid() {
		t.Fatalf("markdown format should be valid")
	}
	if ReportFormat("pdf").IsValid() {
		t.Fatalf("pdf format should not be valid yet")
	}
}
