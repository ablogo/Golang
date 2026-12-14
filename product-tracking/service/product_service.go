package service

import (
	"context"
	"log/slog"
	"regexp"
	"strconv"

	"product-tracking/model"
	"product-tracking/repository"
)

type ProductService struct {
	Repo repository.ProductRepository
	Ctx  context.Context
}

func (s *ProductService) Create(new_product model.Product) (product *model.Product) {
	db_result := s.Repo.Create(s.Ctx, &new_product)

	if db_result != nil {
		return nil
	}

	s.RegisterPrice(new_product.ID, new_product.InitialPrice, "")
	return &new_product
}

func (s *ProductService) RegisterPrice(product_id int, cleaned_price float32, website_text string) error {
	price := model.Price{
		ProductID: product_id,
		Price:     cleaned_price,
		TagText:   website_text,
	}

	db_result := s.Repo.RegisterPrice(s.Ctx, &price)
	return db_result
}

func (s *ProductService) GetById(product_id int, history bool) (product *model.Product) {
	if history {
		product = s.Repo.GetByIdWithHistoricalPrices(s.Ctx, product_id)
	} else {
		product = s.Repo.GetById(s.Ctx, product_id)
	}
	return
}

func (s *ProductService) GetChartInfoById(product_id int) (product *model.ChartInfo) {
	product = s.Repo.GetChartInfoById(s.Ctx, product_id)
	return
}

func (s *ProductService) GetHistoricalLowestPricesById(product_id int) (prices *[]model.Price) {
	prices = s.Repo.GetHistoricalLowestPricesById(s.Ctx, product_id)
	return
}

func (s *ProductService) GetAll(history bool) (products *[]model.Product) {
	if history {
		products = s.Repo.GetAllWithHistoricalPrices(s.Ctx)
	} else {
		products = s.Repo.GetAll(s.Ctx)
	}
	return
}

func (s *ProductService) GetAllToTrack() (products *[]model.Product) {
	products = s.Repo.GetAllToTrack(s.Ctx)
	return
}

func (s *ProductService) GetHistoricalLowestPrices(history bool) (prices *[]model.Price) {
	prices = s.Repo.GetHistoricalLowestPrices(s.Ctx)
	return
}

func (s *ProductService) ChangeTrackedStatus(product_id int) error {
	result := s.Repo.ChangeTrackedStatus(s.Ctx, product_id)
	return result
}

func (s *ProductService) IsLowestPrice(product_id int, price float64) bool {
	result := s.Repo.CallProcedure(s.Ctx, product_id, price)
	return result
}

func (s *ProductService) Delete(product_id int) bool {
	result := s.Repo.Delete(s.Ctx, product_id)

	if result != nil {
		return true
	} else {
		return false
	}
}

func (s *ProductService) Update(updated_product model.Product) bool {
	result := s.Repo.Update(s.Ctx, &updated_product)

	if result == nil {
		return true
	} else {
		return false
	}
}

func (s *ProductService) UpdatePrice(product_id int, price int) bool {
	result := s.Repo.UpdatePrice(s.Ctx, product_id, price)

	if result != nil {
		s.Repo.UpdateTodayHistoricalPrice(s.Ctx, product_id, price)
		return true
	} else {
		return false
	}
}

func (s *ProductService) CleanPrice(product_id int, website_text string) float64 {
	re := regexp.MustCompile(`\d+(?:\.\d+)?%`)
	website_price := re.ReplaceAllString(website_text, "")

	reg := regexp.MustCompile(`[^\d.-]`)
	cleaned_text := reg.ReplaceAllString(website_price, "")

	cleaned_price, err := strconv.ParseFloat(cleaned_text, 32)
	if err != nil {
		slog.Error("Scraped price is not a valid number.", "product_id", product_id)
	}

	return cleaned_price
}
