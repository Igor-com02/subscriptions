package todo

import "time"

type Subscription struct {
	ServiceName string
	Price       int
	UserId      string
	StartDate   time.Time
	StopDate    *time.Time
}

func NewSubscription(serviceName string, price int, userId string, startDate time.Time, stopDate *time.Time) Subscription {
	return Subscription{
		ServiceName: serviceName,
		Price:       price,
		UserId:      userId,
		StartDate:   startDate,
		StopDate:    stopDate,
	}
}
