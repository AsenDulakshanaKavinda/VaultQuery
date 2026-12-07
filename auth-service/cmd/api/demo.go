package main

import (
	"auth_service/internal/config"
	"log"
)


func main1() {
	_, e := config.LoadConfig("configs/config.yaml");
	if e != nil {
		log.Printf("%w", e)
		return
	}
	log.Printf("config")

	_, e = config.LoadSettings()
	if e != nil {
		log.Printf("%w", e)
		return
	}
	log.Printf("env")

}