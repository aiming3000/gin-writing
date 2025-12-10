package main

import (
	"gin-writing/api/conf"
	"gin-writing/api/routes"
)

func main() {
	conf.Init()
	r := routes.NewRouter()
	r.Run(conf.HttpPort)
}
