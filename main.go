package main

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"project_sem/internal/archiveutil"
	"project_sem/internal/models"
	"project_sem/internal/store"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	Store   *store.Store
	Context context.Context
}

func validateParameters(url *url.URL) (parameters models.InputParameters, err error) {
	parameters = models.InputParameters{
		StartDate: time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC),
		MinValue:  0,
		MaxValue:  9999999999999,
	}

	if url.Query().Has("start") {
		start := url.Query().Get("start")

		if start == "" {
			return models.InputParameters{}, errors.New("Start parameter must be set")
		}

		startDate, err := time.Parse(time.DateOnly, start)
		if err != nil {
			return models.InputParameters{}, err
		}

		parameters.StartDate = startDate
	}

	if url.Query().Has("end") {
		end := url.Query().Get("end")

		if end == "" {
			return models.InputParameters{}, errors.New("End parameter must be set")
		}

		endDate, err := time.Parse(time.DateOnly, end)
		if err != nil {
			return models.InputParameters{}, err
		}

		parameters.EndDate = endDate
	}

	if parameters.StartDate.After(parameters.EndDate) {
		return models.InputParameters{}, errors.New("Start date must be earlier than end date")
	}

	if url.Query().Has("min") {
		min := url.Query().Get("min")

		if min == "" {
			return models.InputParameters{}, errors.New("Min parameter must be set")
		}

		minValue, err := strconv.Atoi(min)
		if err != nil {
			return models.InputParameters{}, err
		}

		parameters.MinValue = minValue * 100
	}

	if url.Query().Has("max") {
		max := url.Query().Get("max")

		if max == "" {
			return models.InputParameters{}, errors.New("Max parameter must be set")
		}

		maxValue, err := strconv.Atoi(max)
		if err != nil {
			return models.InputParameters{}, err
		}

		parameters.MaxValue = maxValue * 100
	}

	if parameters.MinValue > parameters.MaxValue {
		return models.InputParameters{}, errors.New("Min parameter must be less than max")
	}

	return parameters, nil
}

func (h *Handler) handlePostApiRequest(w http.ResponseWriter, r *http.Request) {
	allowedArchiveTypeValues := []string{"zip", "tar"}
	var archiveType string
	var buf bytes.Buffer

	if r.URL.Query().Has("type") {
		archiveType = r.URL.Query().Get("type")

		if !slices.Contains(allowedArchiveTypeValues, archiveType) {
			http.Error(w, "Invalid type parameter", http.StatusBadRequest)
			return
		}
	} else {
		archiveType = "zip"
	}

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(32 * 1024 * 1024); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		file, _, err := r.FormFile("file")
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		defer file.Close()

		if _, err := io.Copy(&buf, file); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		if _, err := buf.ReadFrom(r.Body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	var products []models.Product

	switch archiveType {
	case "zip":
		zipReader, err := archiveutil.UnzipFromBuffer(&buf)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		for _, file := range zipReader.File {

			if file.FileInfo().IsDir() || !strings.HasSuffix(file.Name, ".csv") {
				continue
			}

			rc, err := file.Open()

			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			csvReader := csv.NewReader(rc)

			if _, err := csvReader.Read(); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			products, err = archiveutil.ReadCSV(csvReader)

			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			rc.Close()
		}
	case "tar":
		tarReader, err := archiveutil.UnTarFromBuffer(&buf)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		for {
			header, err := tarReader.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			if header.Typeflag == tar.TypeReg && strings.HasSuffix(header.Name, ".csv") {
				csvReader := csv.NewReader(tarReader)

				if _, err := csvReader.Read(); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}

				products, err = archiveutil.ReadCSV(csvReader)

				if err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
			}
		}
	}

	var err error

	data := store.ProductStats{TotalCount: 0, DuplicatesCount: 0, TotalItems: 0, TotalCategories: 0, TotalPrice: "0.00"}
	if len(products) > 0 {
		data, err = h.Store.InsertProducts(h.Context, products)

		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	response, err := json.Marshal(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func (h *Handler) handleGetApiRequest(w http.ResponseWriter, r *http.Request) {
	parameters, err := validateParameters(r.URL)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	products, err := h.Store.QueryProducts(h.Context, parameters)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	buf, err := archiveutil.ProductsToZip(products)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="response.zip"`)
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Write(buf.Bytes())
}

func main() {
	r := chi.NewRouter()

	ctx := context.Background()

	db, err := store.InitConnectionToDB(ctx)

	if err != nil {
		panic(err)
	}

	defer db.Close()

	s := store.New(db)

	err = s.CheckOrCreateTablesInDB(ctx)
	if err != nil {
		panic(err)
	}

	h := &Handler{Store: s, Context: ctx}

	r.Get("/api/v0/prices", h.handleGetApiRequest)
	r.Post("/api/v0/prices", h.handlePostApiRequest)

	err = http.ListenAndServe(":8080", r)

	if err != nil {
		panic(err)
	}
}
