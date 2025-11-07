package services

import (
	"errors"
	"pizzaria/internal/models"
)

func ValidatePizzaPrice(pizza *models.Pizza) error {
	if pizza.Price < 0 {
		return errors.New("price of pizza must be positive")
	}
	return nil
}
