package server

import (
	"Mob/pgl"
	"Mob/todo"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type HTTPHandlers struct {
	conn *pgx.Conn
}

func NewHttpHandlers(conn *pgx.Conn) *HTTPHandlers {
	return &HTTPHandlers{
		conn: conn,
	}
}

/*
pattern: /subscription
method:	POST
info:	JSON in HTTP request body

succeed:

	-status code: 201 Created
	-response body: JSON represent created subscription

failed:

	-status code: 400, 409, 500 ...
	-response body: JSON with error + time
*/
func (h *HTTPHandlers) HandleCreateSubscription(w http.ResponseWriter, r *http.Request) {
	var subscriptionDTO SubscriptionDTO

	var parseStartTime time.Time
	var parseStopTime *time.Time

	if err := json.NewDecoder(r.Body).Decode(&subscriptionDTO); err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	if err := subscriptionDTO.ValidateToCreate(); err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	parseStartTime, err := time.Parse("01-2006", subscriptionDTO.StartDate)
	if err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	if subscriptionDTO.StopDate != "" {
		intermediateStopDate, err := time.Parse("01-2006", subscriptionDTO.StopDate)
		if err != nil {
			SendError(w, err, http.StatusBadRequest)
			return
		}
		parseStopTime = &intermediateStopDate
	}

	todoSubscription := todo.NewSubscription(subscriptionDTO.ServiceName, subscriptionDTO.Price, subscriptionDTO.UserId, parseStartTime, parseStopTime)

	if err := pgl.InsertRow(h.conn, todoSubscription); err != nil {
		SendError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

	SubString, err := json.MarshalIndent(todoSubscription, "", "    ")
	if err != nil {
		log.Println(err)
		return
	}

	if _, err := w.Write(SubString); err != nil {
		log.Println(err)
		return
	}

}

/*
pattern: /subscription?userId={id}
method:	GET
info:	Query params

succeed:

	-status code: 200 Ok
	-response body: JSON represent found subscription

failed:

	-status code: 400, 404, 500 ...
	-response body: JSON with error + time
*/
func (h *HTTPHandlers) HandlerGetUserSubscriptions(w http.ResponseWriter, r *http.Request) {
	userIdQuery := r.URL.Query().Get("userId")

	/*выборка из бд по id ползователя*/
	subscriptions := make([]todo.Subscription, 0, 100)

	subscriptions, err := pgl.SelectSubscription(h.conn, userIdQuery)
	if err != nil {
		SendError(w, err, http.StatusInternalServerError)
		return
	}

	subString, err := json.MarshalIndent(subscriptions, "", "    ")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if _, err := w.Write(subString); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

/*
pattern: /subscription
method:	GET
info:	-

succeed:

	-status code: 200 Ok
	-response body: JSON represent found subscription

failed:

	-status code: 400, 404, 500 ...
	-response body: JSON with error + time
*/
func (h *HTTPHandlers) HandlerListSubscription(w http.ResponseWriter, r *http.Request) {
	subscriptions := make([]todo.Subscription, 0, 100)

	subscriptions, err := pgl.SelectListSubscriptions(h.conn)
	if err != nil {
		SendError(w, err, http.StatusInternalServerError)
		return
	}

	subStr, err := json.MarshalIndent(subscriptions, "", "    ")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if _, err := w.Write(subStr); err != nil {
		log.Println(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

/*
pattern: /subscription?serviceName={name}&userId={id}
method:	PATCH
info:	Query + JSON in HTTP request body

succeed:

	-status code: 200 Ok
	-response body: JSON represent changed subscription

failed:

	-status code: 400, 409, 500 ...
	-response body: JSON with error + time
*/
func (h *HTTPHandlers) HandlerUpdateStopDateSubscription(w http.ResponseWriter, r *http.Request) {
	serviceNameQuery := r.URL.Query().Get("serviceName")
	userIdQuery := r.URL.Query().Get("userId")

	var subscriptionDTO SubscriptionDTO

	if err := json.NewDecoder(r.Body).Decode(&subscriptionDTO); err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	stopDateTime, err := time.Parse("01-2006", subscriptionDTO.StopDate)
	if err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	subscriptions, err := pgl.UpdateSubscriptions(h.conn, serviceNameQuery, userIdQuery, stopDateTime)
	if err != nil {
		SendError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

	subStr, err := json.MarshalIndent(subscriptions, "", "    ")
	if err != nil {
		log.Println(err)
		return
	}

	if _, err := w.Write(subStr); err != nil {
		log.Println(err)
		return
	}

}

/*
pattern: /subscription?serviceName={name}&userId={id}
method:	DELETE
info:	Query params

succeed:

	-status code: 204 No Content
	-response body: -

failed:

	-status code: 500 ...
	-response body: JSON with error + time
*/
func (h *HTTPHandlers) HandlerDeleteSubscrption(w http.ResponseWriter, r *http.Request) {
	serviceNameQuery := r.URL.Query().Get("serviceName")
	userIdQuery := r.URL.Query().Get("userId")

	if err := pgl.DeleteSubscriptions(h.conn, serviceNameQuery, userIdQuery); err != nil {
		SendError(w, err, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

/*
pattern: /subscription?from={from}&to={to}
method:	GET
info:	Query params + JSON with user id and service name

succeed:

	-status code: 204 No Content
	-response body: -

failed:

	-status code: 500 ...
	-response body: JSON with error + time
*/
func (h *HTTPHandlers) HandlerSumSubscriptions(w http.ResponseWriter, r *http.Request) {
	fromDateTime, err := time.Parse("01-2006", r.URL.Query().Get("from"))
	if err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	toDateTime, err := time.Parse("01-2006", r.URL.Query().Get("to"))
	if err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	var subscriptions UserServiceSubscriptionsDTO

	if err := json.NewDecoder(r.Body).Decode(&subscriptions); err != nil {
		SendError(w, err, http.StatusBadRequest)
		return
	}

	sum, err := pgl.SelectUserServiceSubscriptions(h.conn, subscriptions.ServiceName, subscriptions.UserId, fromDateTime, toDateTime)

	sumStr, err := json.MarshalIndent(sum, "", "    ")
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	if _, err := w.Write(sumStr); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	w.WriteHeader(http.StatusOK)
}
