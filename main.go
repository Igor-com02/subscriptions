package main

import (
	"Mob/pgl"
	"Mob/server"
	"context"
	"log"
)

func main() {

	ctx := context.Background()

	//Инициализация подключения к бд
	conn := pgl.ConnectSql(ctx)

	//Насройка сервера
	httpHandlers := server.NewHttpHandlers(conn)
	httpServer := server.NewHTTPServer(httpHandlers)

	if err := httpServer.StartServer(); err != nil {
		log.Println(err)
	}

}
