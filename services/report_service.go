package services

import (
	"kasir-api/handlers/dto/response"
	"kasir-api/repositories"
	"time"
)

type ReportService struct {
	repo *repositories.ReportRepository
}

func NewReportService(repo *repositories.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func (s *ReportService) GenerateSalesSummary() (response.SalesSummary, error) {

	return s.repo.GenerateSalesSummary()
}

func (s *ReportService) GenerateSalesSummaryByDate(startDate time.Time, endDate time.Time) (response.SalesSummary, error) {

	return s.repo.GenerateSalesSummaryByDate(startDate, endDate)
}
