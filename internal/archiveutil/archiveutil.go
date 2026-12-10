package archiveutil

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"project_sem/internal/models"
	"strconv"
	"strings"
	"time"
)

func UnzipFromBuffer(buf *bytes.Buffer) (*zip.Reader, error) {
	data := buf.Bytes()
	bytesReader := bytes.NewReader(data)

	r, err := zip.NewReader(bytesReader, int64(len(data)))

	if err != nil {
		return nil, err
	}

	return r, nil
}

func UnTarFromBuffer(buf *bytes.Buffer) (*tar.Reader, error) {
	data := buf.Bytes()
	bytesReader := bytes.NewReader(data)

	tr := tar.NewReader(bytesReader)

	return tr, nil
}

func ProductsToZip(products []models.Product) (*bytes.Buffer, error) {
	csvData, err := productsToCSV(products)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	fw, err := zw.Create("data.csv")
	if err != nil {
		return nil, err
	}

	if _, err := fw.Write(csvData.Bytes()); err != nil {
		return nil, err
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}

	return &buf, nil
}

func ReadCSV(r *csv.Reader) ([]models.Product, error) {
	var products []models.Product

	const (
		Id         = 0
		Name       = 1
		Category   = 2
		Price      = 3
		CreateDate = 4
	)

	for {
		l, err := r.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, err
		}

		if len(l) < 5 {
			continue
		}

		product := models.Product{
			Id:       l[Id],
			Name:     l[Name],
			Category: l[Category],
		}

		id := strings.TrimSpace(l[Id])
		name := strings.TrimSpace(l[Name])
		category := strings.TrimSpace(l[Category])
		priceStr := strings.TrimSpace(l[Price])
		dateStr := strings.TrimSpace(l[CreateDate])

		if id == "" || name == "" || category == "" || priceStr == "" || dateStr == "" {
			continue
		}

		createDate, err := time.Parse(time.DateOnly, dateStr)
		if err != nil {
			return nil, err
		}

		priceFloat, err := strconv.ParseFloat(priceStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid price value %q: %w", priceStr, err)
		}

		product.Price = int(math.Round(priceFloat * 100))

		products = append(products, models.Product{
			Id:         id,
			Name:       name,
			Category:   category,
			Price:      int(math.Round(priceFloat * 100)),
			CreateDate: createDate,
		})
	}

	return products, nil
}

func productsToCSV(products []models.Product) (*bytes.Buffer, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	if err := w.Write([]string{
		"id", "name", "category", "price", "create_date",
	}); err != nil {
		return nil, err
	}

	for _, p := range products {
		row := []string{
			p.Id,
			p.Name,
			p.Category,
			strconv.FormatFloat(float64(p.Price)/100, 'f', 2, 64),
			p.CreateDate.Format(time.DateOnly),
		}
		if err := w.Write(row); err != nil {
			return nil, err
		}
	}

	w.Flush()
	return &buf, w.Error()
}
