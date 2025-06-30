package constants

import "os"

var (
	IsDevelopment bool = os.Getenv("ENVIRONMENT") != "production"
)
