package main

import (
	"sistemaTenis/internal/queryGenerator"
	"sistemaTenis/repository"
)

func main() {
	repository.Connect()
	queryGenerator.Init()
	repository.Disconnect()
}
