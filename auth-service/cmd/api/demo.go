package main

import (
	"auth_service/internal/config"
	"log"
	"strconv"
)


func main0() {
	_, e := config.LoadConfig("configs/config.yaml");
	if e != nil {
		log.Printf("%w", e)
		return
	}
	log.Printf("config")

	s, e := config.LoadSettings()
	if e != nil {
		log.Printf("%w", e)
		return
	}
	log.Printf("%s", strconv.Itoa(s.SMTPPort))
}