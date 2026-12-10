package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"project_sem/internal/models"
	"time"

	"github.com/Masterminds/squirrel"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type Store struct {
	DB *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{DB: db}
}

type ProductStats struct {
	TotalCount      int    `json:"total_count"`
	DuplicatesCount int    `json:"duplicates_count"`
	TotalItems      int    `json:"total_items"`
	TotalCategories int    `json:"total_categories"`
	TotalPrice      string `json:"total_price"`
}

func (s Store) QueryProducts(ctx context.Context, parameters models.InputParameters) ([]models.Product, error) {
	products := make([]models.Product, 0)

	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

	query := psql.Select("product_id, name, category, price, create_date").From(`"project-sem-1".prices`)

	query = query.Where("create_date BETWEEN ?::date AND ?::date", parameters.StartDate.Format(time.DateOnly), parameters.EndDate.Format(time.DateOnly))
	query = query.Where("price BETWEEN ? AND ?", parameters.MinValue, parameters.MaxValue)

	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := query.RunWith(s.DB).QueryContext(queryCtx)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var product models.Product

		err = rows.Scan(&product.Id, &product.Name, &product.Category, &product.Price, &product.CreateDate)

		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	err = rows.Err()

	if err != nil {
		return nil, err
	}

	return products, nil
}

func InitConnectionToDB(ctx context.Context) (*sql.DB, error) {
	userEnv := os.Getenv("POSTGRES_USER")
	passwordEnv := os.Getenv("POSTGRES_PASSWORD")
	dbEnv := os.Getenv("POSTGRES_DB")
	hostEnv := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")

	if hostEnv == "" {
		log.Fatal("POSTGRES_HOST is not set")
	}

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		userEnv, passwordEnv, hostEnv, port, dbEnv,
	)

	log.Println(dsn)

	if dsn == "" {
		return nil, errors.New("Can not build DSN. Make sure that all connections settings were set correctly.")
	}

	db, err := sql.Open("pgx", dsn)

	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func (s Store) InsertProducts(ctx context.Context, products []models.Product) (ProductStats, error) {
	tx, err := s.DB.Begin()

	if err != nil {
		return ProductStats{}, err
	}

	defer tx.Rollback()

	execStmt, err := tx.PrepareContext(ctx,
		`INSERT INTO "project-sem-1".prices (product_id, name, category, price, create_date) `+
			` VALUES($1,$2,$3,$4,$5) `+
			`ON CONFLICT (product_id) DO NOTHING;`)

	if err != nil {
		return ProductStats{}, err
	}

	defer execStmt.Close()

	result := ProductStats{}
	categories := make(map[string]int)
	totalPrice := 0

	for _, product := range products {
		res, err := execStmt.ExecContext(ctx,
			product.Id, product.Name, product.Category, product.Price, product.CreateDate)

		if err != nil {
			tx.Rollback()
			return ProductStats{}, err
		}

		if n, _ := res.RowsAffected(); n == 0 {
			result.DuplicatesCount++
			continue
		}

		result.TotalItems++

		_, ok := categories[product.Category]
		if ok {
			categories[product.Category]++
		} else {
			categories[product.Category] = 1
		}

		totalPrice += product.Price
		result.TotalCount++
	}

	if err := tx.Commit(); err != nil {
		return ProductStats{}, err
	}

	result.TotalPrice = fmt.Sprintf("%.2f", float64(totalPrice)/100)
	result.TotalCategories = len(categories)

	return result, nil
}

func (s Store) CheckOrCreateTablesInDB(ctx context.Context) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS "project-sem-1"`); err != nil {
		return err
	}

	query := `
	CREATE TABLE IF NOT EXISTS "project-sem-1".prices (
		id SERIAL PRIMARY KEY,
		product_id TEXT NOT NULL,
		name TEXT NOT NULL,
		category TEXT NOT NULL,
		price INT NOT NULL,
		create_date DATE NOT NULL,
		UNIQUE(product_id)
	);
	`

	if _, err := tx.ExecContext(ctx, query); err != nil {
		return err
	}

	return tx.Commit()
}
