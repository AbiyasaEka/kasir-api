package repositories

import (
	"database/sql"
	"kasir-api/handlers/dto/response"
	"time"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (repo *ReportRepository) GenerateSalesSummary() (response.SalesSummary, error) {

	salesSummary := response.SalesSummary{}

	queryTotalAmount := "SELECT sum(total_amount) FROM transactions WHERE created_at::date = CURRENT_DATE"
	err := repo.db.QueryRow(queryTotalAmount).Scan(&salesSummary.TotalRevenue)

	queryTotalCount := "SELECT count(total_amount) FROM transactions WHERE created_at::date = CURRENT_DATE"
	err = repo.db.QueryRow(queryTotalCount).Scan(&salesSummary.TotalTransaksi)

	queryProdukTerlaris := `
        SELECT   p.name, SUM(td.quantity) as total_sold
        FROM transaction_details td
        JOIN transactions t ON td.transaction_id = t.id
        JOIN products p ON td.product_id = p.id
        WHERE DATE(t.created_at) = CURRENT_DATE
        GROUP BY p.id, p.name
        ORDER BY total_sold DESC
        LIMIT 1`
	err = repo.db.QueryRow(queryProdukTerlaris).Scan(&salesSummary.ProdukTerlaris.Nama,
		&salesSummary.ProdukTerlaris.QtyTerjual)

	if err != nil {
		return salesSummary, err
	}

	return salesSummary, nil
}

func (repo *ReportRepository) GenerateSalesSummaryByDate(startDate time.Time, endDate time.Time) (response.SalesSummary, error) {

	salesSummary := response.SalesSummary{}

	queryTotalAmount := "SELECT sum(total_amount) FROM transactions WHERE created_at::date BETWEEN $1 AND $2"
	err := repo.db.QueryRow(queryTotalAmount, startDate, endDate).Scan(&salesSummary.TotalRevenue)

	queryTotalCount := "SELECT count(total_amount) FROM transactions WHERE created_at::date BETWEEN $1 AND $2"
	err = repo.db.QueryRow(queryTotalCount, startDate, endDate).Scan(&salesSummary.TotalTransaksi)

	queryProdukTerlaris := `
        SELECT   p.name, SUM(td.quantity) as total_sold
        FROM transaction_details td
        JOIN transactions t ON td.transaction_id = t.id
        JOIN products p ON td.product_id = p.id
        WHERE DATE(t.created_at) BETWEEN $1 AND $2
        GROUP BY p.id, p.name
        ORDER BY total_sold DESC
        LIMIT 1`
	err = repo.db.QueryRow(queryProdukTerlaris, startDate, endDate).Scan(&salesSummary.ProdukTerlaris.Nama,
		&salesSummary.ProdukTerlaris.QtyTerjual)

	if err != nil {
		return salesSummary, err
	}

	return salesSummary, nil
}
