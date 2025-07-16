package main

import "web-service-gin/routes"

func main() {
	r := routes.SetupRouter()
	r.Run("localhost:8080")
}
