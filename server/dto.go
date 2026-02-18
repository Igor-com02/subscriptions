package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"
)

type SubscriptionDTO struct {
	ServiceName string `json:"service_name"`
	Price       int    `json:"price"`
	UserId      string `json:"user_id"`
	StartDate   string `json:"start_date"`
	StopDate    string `json:"stop_date"`
}

type UserServiceSubscriptionsDTO struct {
	ServiceName string `json:"service_name"`
	UserId      string `json:"user_id"`
}

type ErrorDTO struct {
	Message string
	Time    time.Time
}

func (s *SubscriptionDTO) ValidateToCreate() error {
	if s.ServiceName == "" {
		return errors.New("Service name is empty!")
	}

	//Можно не проверять, так как бывают бесплатные подписки, но тут мы предполагаем, что такого не может быть
	if s.Price == 0 {
		return errors.New("Price is empty!")
	}

	if s.UserId == "" {
		return errors.New("User id is empty!")
	}

	if s.StartDate == "" {
		return errors.New("No date")
	}

	return nil
}

func (e ErrorDTO) ErrDTOtoString() string {
	mes, err := json.MarshalIndent(e, "", "    ")
	if err != nil {
		fmt.Println("Failed convert struct to string:", err)
		return ""
	}

	return string(mes)
}

func SendError(w http.ResponseWriter, err error, code int) {
	log.Println(err)

	errDTO := ErrorDTO{
		Message: err.Error(),
		Time:    time.Now(),
	}

	http.Error(w, errDTO.ErrDTOtoString(), code)
}
