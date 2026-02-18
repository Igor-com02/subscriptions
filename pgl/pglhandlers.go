package pgl

import (
	"Mob/todo"
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

var mtx sync.RWMutex

func InsertRow(conn *pgx.Conn, subscription todo.Subscription) error {
	mtx.Lock()
	defer mtx.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlQuery := `
		INSERT INTO users_subscriptions (service_name, price, user_id, start_date, stop_date)
		VALUES ($1, $2, $3, $4, $5)
	`

	if _, err := conn.Exec(ctx, sqlQuery, subscription.ServiceName, subscription.Price, subscription.UserId, subscription.StartDate, subscription.StopDate); err != nil {
		return err
	}

	return nil
}

func SelectSubscription(conn *pgx.Conn, userId string) ([]todo.Subscription, error) {
	mtx.RLock()
	defer mtx.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	subscriptions := make([]todo.Subscription, 0, 10)

	sqlQuery := `
		SELECT * FROM users_subscriptions 
		WHERE user_id = $1
	`

	rows, err := conn.Query(ctx, sqlQuery, userId)
	if err != nil {
		return []todo.Subscription{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var sub todo.Subscription

		err := rows.Scan(
			&sub.ServiceName,
			&sub.Price,
			&sub.UserId,
			&sub.StartDate,
			&sub.StopDate)

		if err != nil {
			return []todo.Subscription{}, err
		}

		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil
}

func SelectListSubscriptions(conn *pgx.Conn) ([]todo.Subscription, error) {
	mtx.RLock()
	defer mtx.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	subscriptions := make([]todo.Subscription, 0, 10)

	sqlQuery := `
		SELECT * FROM users_subscriptions
	`

	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		return []todo.Subscription{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var sub todo.Subscription

		err := rows.Scan(
			&sub.ServiceName,
			&sub.Price,
			&sub.UserId,
			&sub.StartDate,
			&sub.StopDate)

		if err != nil {
			return []todo.Subscription{}, err
		}

		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil

}

func UpdateSubscriptions(conn *pgx.Conn, serviceName string, userId string, timeStop time.Time) ([]todo.Subscription, error) {
	mtx.Lock()
	defer mtx.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	subscriptions := make([]todo.Subscription, 0, 10)

	sqlQuery := `
		UPDATE users_subscriptions
		SET stop_date = $1
		WHERE service_name = $2 AND user_id = $3
		RETURNING *
	`

	rows, err := conn.Query(ctx, sqlQuery, timeStop, serviceName, userId)
	if err != nil {
		return []todo.Subscription{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var sub todo.Subscription

		err := rows.Scan(
			&sub.ServiceName,
			&sub.Price,
			&sub.UserId,
			&sub.StartDate,
			&sub.StopDate)

		if err != nil {
			return []todo.Subscription{}, err
		}

		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil
}

func DeleteSubscriptions(conn *pgx.Conn, serviceName string, userId string) error {
	mtx.Lock()
	defer mtx.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlQuery := `
		DELETE FROM users_subscriptions
		WHERE service_name = $1 AND user_id = $2;
	`

	if _, err := conn.Exec(ctx, sqlQuery, serviceName, userId); err != nil {
		return err
	}

	return nil
}

func SelectUserServiceSubscriptions(conn *pgx.Conn, serviceName string, userId string, fromDate time.Time, toDate time.Time) (int, error) {
	mtx.RLock()
	defer mtx.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlQuery := `
		SELECT SUM(price) AS total_price
		FROM users_subscriptions
		WHERE service_name = $1
  		AND user_id = $2
  		AND start_date >= $3
  		AND stop_date <= $4;
	`
	rows, err := conn.Query(ctx, sqlQuery, serviceName, userId, fromDate, toDate)
	if err != nil {
		return 0, err
	}
	defer rows.Close()

	var Sum int

	for rows.Next() {

		err := rows.Scan(&Sum)

		if err != nil {
			return 0, err
		}
	}

	return Sum, err
}
