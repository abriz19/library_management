package main

import (
	"library_management/concurrency"
	"library_management/controllers"
	"library_management/services"
)

func main() {
	library := services.NewLibrary()

	go concurrency.StartReservationWorker(library)

	controller := controllers.NewLibraryController(library)
	controller.Start()
}
