package server

import (
	"errors"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

type HTTPServer struct {
	httpHandlers *HTTPHandlers
}

func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

func (s *HTTPServer) StartServer() error {

	connString := os.Getenv("APP_PORT")
	router := mux.NewRouter()

	router.Path("/subscription").Methods("POST").HandlerFunc(s.httpHandlers.HandleCreateSubscription)
	router.Path("/subscription").Methods("GET").Queries("userId", "{id}").HandlerFunc(s.httpHandlers.HandlerGetUserSubscriptions)
	router.Path("/subscription").Methods("GET").Queries("from", "{from}", "to", "{to}").HandlerFunc(s.httpHandlers.HandlerSumSubscriptions)
	router.Path("/subscription").Methods("GET").HandlerFunc(s.httpHandlers.HandlerListSubscription)
	router.Path("/subscription").Methods("PATCH").Queries("serviceName", "{name}", "userId", "{id}").HandlerFunc(s.httpHandlers.HandlerUpdateStopDateSubscription)
	router.Path("/subscription").Methods("DELETE").Queries("serviceName", "{name}", "userId", "{id}").HandlerFunc(s.httpHandlers.HandlerDeleteSubscrption)

	if err := http.ListenAndServe(connString, router); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}

	return nil
}
