package models

import "time"

type Product struct {
	Id         string
	CreateDate time.Time
	Name       string
	Category   string
	Price      int
}

type InputParameters struct {
	StartDate time.Time
	EndDate   time.Time
	MinValue  int
	MaxValue  int
}
